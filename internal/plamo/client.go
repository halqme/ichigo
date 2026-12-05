// Package plamo talks to a llama.cpp server (llama-server) that serves a
// PlaMo Translate model through its OpenAI-compatible API.
//
// The model's chat template turns chat_template_kwargs (target_lang,
// source_lang, form, glossary, context) into the PFML prompt, so requests
// stay plain chat completions.
package plamo

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"unicode"
)

// Client calls one server.
type Client struct {
	base string
	http *http.Client
}

// NewClient returns a client for the server at serverURL, such as
// "http://127.0.0.1:8080". A trailing "/v1" is accepted and dropped.
func NewClient(serverURL string, hc *http.Client) (*Client, error) {
	base, err := NormalizeURL(serverURL)
	if err != nil {
		return nil, err
	}
	if hc == nil {
		hc = http.DefaultClient
	}
	return &Client{base: base, http: hc}, nil
}

// NormalizeURL validates a server URL and returns it without a trailing
// slash or "/v1".
func NormalizeURL(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", errors.New("サーバー URL が空です")
	}
	if !strings.Contains(s, "://") {
		s = "http://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", fmt.Errorf("サーバー URL が不正です: %q", raw)
	}
	u.RawQuery, u.Fragment = "", ""
	u.Path = strings.TrimSuffix(strings.TrimRight(u.Path, "/"), "/v1")
	return strings.TrimRight(u.String(), "/"), nil
}

// Models lists the ids of the models the server offers.
func (c *Client) Models(ctx context.Context) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/v1/models", nil)
	if err != nil {
		return nil, err
	}
	res, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("サーバーに接続できません: %w", err)
	}
	defer res.Body.Close()
	if err := checkStatus(res); err != nil {
		return nil, err
	}
	var body struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("モデル一覧を読めません: %w", err)
	}
	ids := make([]string, 0, len(body.Data))
	for _, m := range body.Data {
		ids = append(ids, m.ID)
	}
	return ids, nil
}

// PickModel returns the first id that names a PlaMo Translate model.
func PickModel(ids []string) (string, bool) {
	for _, id := range ids {
		l := strings.ToLower(id)
		if strings.Contains(l, "plamo") && strings.Contains(l, "translate") {
			return id, true
		}
	}
	return "", false
}

// Term is a glossary entry: source is always translated as target.
type Term struct {
	Source string `json:"source"`
	Target string `json:"target"`
}

// Options are the translation settings the chat template understands.
// Empty fields are left out.
type Options struct {
	// TargetLang is a language code such as "ja", "en", "zh-hans" or
	// "ja-easy"; "auto" (or "") translates Japanese into English and other
	// text into Japanese.
	TargetLang string `json:"targetLang"`
	// SourceLang needs a concrete TargetLang; "" detects it.
	SourceLang string `json:"sourceLang,omitempty"`
	// Form is "polite" or "plain", for TargetLang "ja" only.
	Form     string `json:"form,omitempty"`
	Glossary []Term `json:"glossary,omitempty"`
	// Context is reference text the model reads but does not translate.
	Context string `json:"context,omitempty"`
}

// Turn is an earlier source text and its translation, given to the model
// so that consecutive chunks stay consistent.
type Turn struct {
	Source, Translation string
}

// Stream translates text with model, calling onDelta with each piece of
// the translation as it is generated.
func (c *Client) Stream(ctx context.Context, model, text string, history []Turn, opt Options, onDelta func(string) error) error {
	body, err := json.Marshal(chatRequest(model, text, history, opt))
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("サーバーに接続できません: %w", err)
	}
	defer res.Body.Close()
	if err := checkStatus(res); err != nil {
		return err
	}
	return readEvents(res.Body, onDelta)
}

func chatRequest(model, text string, history []Turn, opt Options) map[string]any {
	messages := make([]map[string]string, 0, 2*len(history)+1)
	for _, t := range history {
		messages = append(messages,
			map[string]string{"role": "user", "content": t.Source},
			map[string]string{"role": "assistant", "content": t.Translation})
	}
	messages = append(messages, map[string]string{"role": "user", "content": text})

	kwargs := map[string]any{}
	if opt.TargetLang != "" {
		kwargs["target_lang"] = opt.TargetLang
	}
	if opt.SourceLang != "" {
		kwargs["source_lang"] = opt.SourceLang
	}
	if opt.Form != "" {
		kwargs["form"] = opt.Form
	}
	if len(opt.Glossary) > 0 {
		kwargs["glossary"] = opt.Glossary
	}
	if strings.TrimSpace(opt.Context) != "" {
		kwargs["context"] = opt.Context
	}
	return map[string]any{
		"model":                model,
		"stream":               true,
		"temperature":          0,
		"messages":             messages,
		"chat_template_kwargs": kwargs,
	}
}

// readEvents reads an OpenAI-style server-sent event stream.
func readEvents(r io.Reader, onDelta func(string) error) error {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for sc.Scan() {
		data, ok := strings.CutPrefix(sc.Text(), "data:")
		if !ok {
			continue
		}
		data = strings.TrimSpace(data)
		if data == "[DONE]" {
			return nil
		}
		var chunk struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
			} `json:"choices"`
			Error *apiError `json:"error"`
		}
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			return fmt.Errorf("応答を読めません: %w", err)
		}
		if chunk.Error != nil {
			return chunk.Error
		}
		for _, ch := range chunk.Choices {
			if ch.Delta.Content == "" {
				continue
			}
			if err := onDelta(ch.Delta.Content); err != nil {
				return err
			}
		}
	}
	return sc.Err()
}

type apiError struct {
	Message string `json:"message"`
}

func (e *apiError) Error() string { return "サーバーエラー: " + e.Message }

func checkStatus(res *http.Response) error {
	if res.StatusCode/100 == 2 {
		return nil
	}
	b, _ := io.ReadAll(io.LimitReader(res.Body, 64*1024))
	var body struct {
		Error *apiError `json:"error"`
	}
	if json.Unmarshal(b, &body) == nil && body.Error != nil && body.Error.Message != "" {
		return fmt.Errorf("%s (HTTP %d)", body.Error.Error(), res.StatusCode)
	}
	return fmt.Errorf("サーバーエラー: HTTP %d %s", res.StatusCode, strings.TrimSpace(string(b)))
}

// resolve replaces the automatic switch between Japanese and English by
// the direction text needs. The model's own switch leaves short Japanese,
// such as a list of labels, as it is, so the direction is decided here,
// once for the whole text, from its scripts.
func (o Options) resolve(text string) Options {
	if o.TargetLang != "" && o.TargetLang != "auto" {
		return o
	}
	if isMostlyJapanese(text) {
		o.SourceLang, o.TargetLang = "ja", "en"
	} else {
		o.SourceLang, o.TargetLang = "en", "ja"
	}
	o.Form = ""
	return o
}

// isMostlyJapanese tells whether text is written more in kana and kanji
// than in Latin letters, a Japanese character counting for a few letters
// as it holds about a syllable.
func isMostlyJapanese(text string) bool {
	japanese, latin := 0, 0
	for _, r := range text {
		switch {
		case unicode.In(r, unicode.Hiragana, unicode.Katakana, unicode.Han):
			japanese++
		case unicode.Is(unicode.Latin, r):
			latin++
		}
	}
	return japanese > 0 && japanese*3 >= latin
}
