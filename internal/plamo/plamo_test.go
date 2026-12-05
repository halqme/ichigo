package plamo

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNormalizeURL(t *testing.T) {
	for in, want := range map[string]string{
		"http://10.0.0.1:8080":     "http://10.0.0.1:8080",
		" http://10.0.0.1:8080/ ":  "http://10.0.0.1:8080",
		"http://10.0.0.1:8080/v1/": "http://10.0.0.1:8080",
		"localhost:8080":           "http://localhost:8080",
		"https://x.example/llm/v1": "https://x.example/llm",
	} {
		got, err := NormalizeURL(in)
		if err != nil || got != want {
			t.Errorf("NormalizeURL(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", "ftp://x", "http://"} {
		if _, err := NormalizeURL(in); err == nil {
			t.Errorf("NormalizeURL(%q) succeeded", in)
		}
	}
}

func TestPickModel(t *testing.T) {
	got, ok := PickModel([]string{"LiquidAI/LFM3", "pfnet/plamo-3-translate-2b-GGUF:Q4_K_M"})
	if !ok || got != "pfnet/plamo-3-translate-2b-GGUF:Q4_K_M" {
		t.Errorf("PickModel = %q, %v", got, ok)
	}
	if _, ok := PickModel([]string{"pfnet/plamo-2-1b"}); ok {
		t.Error("picked a model that does not translate")
	}
}

// fakeServer answers like llama-server, streaming the reply in pieces, and
// records the last chat request.
func fakeServer(t *testing.T, reply func(req map[string]any) []string) (*Client, *map[string]any) {
	t.Helper()
	var last map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/models":
			fmt.Fprint(w, `{"data":[{"id":"other"},{"id":"pfnet/plamo-3-translate"}]}`)
		case "/v1/chat/completions":
			if err := json.NewDecoder(r.Body).Decode(&last); err != nil {
				t.Error(err)
			}
			if text := lastUser(last); strings.Contains(text, "BAD") {
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprint(w, `{"error":{"code":400,"message":"form requires ja"}}`)
				return
			}
			for _, piece := range reply(last) {
				b, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"delta": map[string]any{"content": piece}}}})
				fmt.Fprintf(w, "data: %s\n\n", b)
			}
			fmt.Fprint(w, "data: [DONE]\n\n")
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	c, err := NewClient(srv.URL+"/v1", srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	return c, &last
}

func lastUser(req map[string]any) string {
	msgs := req["messages"].([]any)
	return msgs[len(msgs)-1].(map[string]any)["content"].(string)
}

func TestModels(t *testing.T) {
	c, _ := fakeServer(t, nil)
	ids, err := c.Models(context.Background())
	if err != nil || strings.Join(ids, ",") != "other,pfnet/plamo-3-translate" {
		t.Fatalf("Models = %v, %v", ids, err)
	}
}

func TestStreamSendsOptionsAndHistory(t *testing.T) {
	c, last := fakeServer(t, func(map[string]any) []string { return []string{"こん", "にちは"} })
	var got strings.Builder
	err := c.Stream(context.Background(), "m", "Hello", []Turn{{Source: "Hi", Translation: "やあ"}},
		Options{TargetLang: "ja", SourceLang: "en", Form: "polite", Glossary: []Term{{Source: "fox", Target: "キツネ"}}, Context: "  "},
		func(d string) error { got.WriteString(d); return nil })
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != "こんにちは" {
		t.Errorf("translation = %q", got.String())
	}
	b, _ := json.Marshal(*last)
	want := `{"chat_template_kwargs":{"form":"polite","glossary":[{"source":"fox","target":"キツネ"}],"source_lang":"en","target_lang":"ja"},` +
		`"messages":[{"content":"Hi","role":"user"},{"content":"やあ","role":"assistant"},{"content":"Hello","role":"user"}],` +
		`"model":"m","stream":true,"temperature":0}`
	if string(b) != want {
		t.Errorf("request =\n%s\nwant\n%s", b, want)
	}
}

func TestStreamReportsServerError(t *testing.T) {
	c, _ := fakeServer(t, nil)
	err := c.Stream(context.Background(), "m", "BAD", nil, Options{}, func(string) error { return nil })
	if err == nil || !strings.Contains(err.Error(), "form requires ja") {
		t.Fatalf("err = %v", err)
	}
}

func TestStreamStopsWhenCallbackFails(t *testing.T) {
	c, _ := fakeServer(t, func(map[string]any) []string { return []string{"a", "b", "c"} })
	stop := fmt.Errorf("stop")
	n := 0
	err := c.Stream(context.Background(), "m", "x", nil, Options{}, func(string) error { n++; return stop })
	if err != stop || n != 1 {
		t.Fatalf("err = %v after %d deltas", err, n)
	}
}
