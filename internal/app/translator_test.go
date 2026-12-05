package app

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"ichigo/internal/config"
	"ichigo/internal/translation"
)

// hold, as a piece of a reply, makes the server wait for release before
// it sends the rest.
const hold = "\x00hold"

// translationServer serves a model that replies to a text containing a
// key of replies with its pieces, streamed.
func translationServer(t *testing.T, replies map[string][]string) (url string, release func()) {
	t.Helper()
	released := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var pieces []string
		for key, reply := range replies {
			if strings.Contains(string(body), key) {
				pieces = reply
			}
		}
		if pieces == nil {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"error":{"code":400,"message":"no reply"}}`)
			return
		}
		for _, piece := range pieces {
			if piece == hold {
				select {
				case <-released:
				case <-r.Context().Done():
					return
				}
				continue
			}
			b, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"delta": map[string]any{"content": piece}}}})
			fmt.Fprintf(w, "data: %s\n\n", b)
			w.(http.Flusher).Flush()
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	var once sync.Once
	release = func() { once.Do(func() { close(released) }) }
	t.Cleanup(srv.Close)
	t.Cleanup(release)
	return srv.URL, release
}

// mainThread stands for the app's main thread: what runs on it runs one
// at a time.
type mainThread struct{ mu sync.Mutex }

func (m *mainThread) run(fn func()) {
	m.mu.Lock()
	defer m.mu.Unlock()
	fn()
}

// waitFor waits until ok, run on the main thread, is true.
func (m *mainThread) waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		var done bool
		m.run(func() { done = ok() })
		if done {
			return
		}
	}
	t.Fatalf("waited in vain for %s", what)
}

// newTestTranslator returns a translator with the server at url, and
// the main thread it runs on.
func newTestTranslator(url string) (*translator, *mainThread) {
	settings := config.Settings{ServerURL: url, Model: "test/plamo-translate:Q4", TargetLang: "ja"}
	m := &mainThread{}
	t := newTranslator(&settings, translation.NewCache(cacheSize), func() {})
	t.onMain = m.run
	return t, m
}

func ended(t *translator) func() bool { return func() bool { return t.running == nil } }

func TestATranslatorShowsTheWholeTranslationWithTheModel(t *testing.T) {
	url, _ := translationServer(t, map[string][]string{"Hello": {"こん", "にちは"}})
	tr, m := newTestTranslator(url)
	m.run(func() {
		tr.input = "Hello"
		tr.translate()
	})
	m.waitFor(t, "the end", ended(tr))
	m.run(func() {
		if tr.output != "こんにちは" || tr.running != nil || tr.stale || tr.err != "" {
			t.Errorf("output %q, running %v, stale %v, err %q", tr.output, tr.running != nil, tr.stale, tr.err)
		}
		if !strings.HasPrefix(tr.meta, "plamo-translate · ") {
			t.Errorf("meta = %q, want the model and the time", tr.meta)
		}
	})
}

func TestTheTranslationShowsAsItStreams(t *testing.T) {
	url, release := translationServer(t, map[string][]string{"Hello": {"こん", hold, "にちは"}})
	tr, m := newTestTranslator(url)
	var shown []string
	tr.changed = func() { shown = append(shown, tr.output) }
	m.run(func() {
		tr.input = "Hello"
		tr.translate()
	})
	m.waitFor(t, "the first piece shown", func() bool { return slices.Contains(shown, "こん") })
	release()
	m.waitFor(t, "the end", ended(tr))
	m.run(func() {
		if shown[len(shown)-1] != "こんにちは" {
			t.Errorf("shown last: %q, want the whole translation", shown[len(shown)-1])
		}
	})
}

func TestANewerTranslationKeepsTheOlderOneOut(t *testing.T) {
	url, release := translationServer(t, map[string][]string{
		"first":  {"一", hold, "番目"},
		"second": {"二番目"},
	})
	tr, m := newTestTranslator(url)
	m.run(func() {
		tr.input = "first"
		tr.translate()
	})
	m.waitFor(t, "the first piece", func() bool { return tr.output == "一" })
	m.run(func() {
		tr.input = "second"
		tr.translate()
	})
	release()
	m.waitFor(t, "the end", ended(tr))
	time.Sleep(50 * time.Millisecond) // for a late piece of the first to arrive
	m.run(func() {
		if tr.output != "二番目" {
			t.Errorf("output = %q, want the second translation only", tr.output)
		}
	})
}

func TestAFailedTranslationSaysWhy(t *testing.T) {
	url, _ := translationServer(t, nil)
	tr, m := newTestTranslator(url)
	m.run(func() {
		tr.input = "unknown"
		tr.translate()
	})
	m.waitFor(t, "the end", ended(tr))
	m.run(func() {
		if !strings.Contains(tr.err, "no reply") || tr.running != nil {
			t.Errorf("err %q, running %v", tr.err, tr.running != nil)
		}
	})
}

func TestTranslatingNoTextClearsTheTranslation(t *testing.T) {
	tr, m := newTestTranslator("http://127.0.0.1:1") // nothing listens
	m.run(func() {
		tr.output, tr.meta = "前の訳", "plamo · 1.0 秒"
		tr.input = "  \n"
		tr.translate()
		if tr.output != "" || tr.meta != "" || tr.running != nil || tr.err != "" {
			t.Errorf("output %q, meta %q, running %v, err %q", tr.output, tr.meta, tr.running != nil, tr.err)
		}
	})
}
func TestAMovedTranslationGoesOnInTheOtherOne(t *testing.T) {
	url, release := translationServer(t, map[string][]string{"first": {"一", hold, "番目"}})
	from, m := newTestTranslator(url)
	to := newTranslator(from.settings, from.cache, func() {})
	to.onMain = m.run
	m.run(func() {
		to.input, to.output = "前の原文", "前の訳"
		from.input = "first"
		from.translate()
	})
	m.waitFor(t, "the first piece", func() bool { return from.output == "一" })
	m.run(func() { from.moveTo(to) })
	release()
	m.waitFor(t, "the end", ended(to))
	m.run(func() {
		if to.input != "first" || to.output != "一番目" || to.err != "" {
			t.Errorf("moved to: input %q, output %q, err %q", to.input, to.output, to.err)
		}
		if from.output != "一" || from.running != nil {
			t.Errorf("moved from: output %q, running %v", from.output, from.running != nil)
		}
	})
}

func TestTextTypedAndMovedIsTranslatedInTheOtherOne(t *testing.T) {
	url, _ := translationServer(t, map[string][]string{"typed": {"入力"}})
	from, m := newTestTranslator(url)
	from.settings.AutoTranslate = true
	to := newTranslator(from.settings, from.cache, func() {})
	to.onMain = m.run
	m.run(func() {
		from.input = "typed"
		from.schedule()
		from.moveTo(to)
	})
	m.waitFor(t, "the translation moved to", func() bool { return to.output == "入力" })
	m.run(func() {
		if from.output != "" || from.running != nil {
			t.Errorf("moved from: output %q, running %v", from.output, from.running != nil)
		}
	})
}
