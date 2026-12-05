package translation

import (
	"testing"

	"ichigo/internal/config"
	"ichigo/internal/plamo"
)

func baseRequest() Request {
	return Request{
		ServerURL: "http://127.0.0.1:8080",
		Model:     "plamo-3-translate",
		Text:      "The quick brown fox.",
		Options: plamo.Options{
			TargetLang: "ja",
			SourceLang: "en",
			Form:       "polite",
			Glossary:   []plamo.Term{{Source: "fox", Target: "キツネ"}},
			Context:    "A typing exercise.",
		},
	}
}

func TestKeyIsTheSameForTheSameConditions(t *testing.T) {
	a, b := baseRequest(), baseRequest()
	if a.Key() != b.Key() {
		t.Error("equal requests have different keys")
	}

	a.Options.Context, a.Options.Glossary = "", nil
	b.Options.Context, b.Options.Glossary = " \n", []plamo.Term{}
	if a.Key() != b.Key() {
		t.Error("a blank context or an empty glossary counts as one")
	}
}

func TestKeyDiffersForAnyCondition(t *testing.T) {
	base := baseRequest().Key()
	for name, change := range map[string]func(*Request){
		"text":     func(r *Request) { r.Text = "The quick brown dog." },
		"source":   func(r *Request) { r.Options.SourceLang = "" },
		"target":   func(r *Request) { r.Options.TargetLang = "ja-easy" },
		"form":     func(r *Request) { r.Options.Form = "plain" },
		"model":    func(r *Request) { r.Model = "" },
		"server":   func(r *Request) { r.ServerURL = "http://127.0.0.1:8081" },
		"term":     func(r *Request) { r.Options.Glossary = []plamo.Term{{Source: "fox", Target: "狐"}} },
		"glossary": func(r *Request) { r.Options.Glossary = nil },
		"terms": func(r *Request) {
			r.Options.Glossary = append(r.Options.Glossary, plamo.Term{Source: "dog", Target: "犬"})
		},
		"context": func(r *Request) { r.Options.Context = "A news headline." },
		// Fields run into each other when joined: the encoding keeps them
		// apart.
		"boundary": func(r *Request) {
			r.Model, r.Text = "plamo-3-translate"+"The quick", " brown fox."
		},
	} {
		r := baseRequest()
		change(&r)
		if r.Key() == base {
			t.Errorf("changing the %s keeps the key", name)
		}
	}
}

func TestNewRequestTakesTheActivePreset(t *testing.T) {
	s := config.Default()
	s.TargetLang, s.Form = "ja", config.FormPlain
	s = s.AddPreset(config.Preset{Name: "動物", Glossary: []plamo.Term{{Source: "fox", Target: "キツネ"}}, Context: "絵本"})
	r := NewRequest(s, "fox")
	o := r.Options
	if r.ServerURL != s.ServerURL || r.Text != "fox" || o.TargetLang != "ja" || o.Form != "plain" ||
		len(o.Glossary) != 1 || o.Context != "絵本" {
		t.Errorf("request = %+v", r)
	}
}

func TestCacheForgetsTheLeastRecentlyUsed(t *testing.T) {
	key := func(text string) Key { return Request{Text: text}.Key() }
	c := NewCache(2)
	c.Add(key("a"), Entry{Text: "A"})
	c.Add(key("b"), Entry{Text: "B"})
	if _, ok := c.Get(key("a")); !ok { // a is now used more recently than b
		t.Fatal("a is gone")
	}
	c.Add(key("c"), Entry{Text: "C"})
	if _, ok := c.Get(key("b")); ok {
		t.Error("b was kept over a, used since")
	}
	for text, want := range map[string]string{"a": "A", "c": "C"} {
		if e, ok := c.Get(key(text)); !ok || e.Text != want {
			t.Errorf("%s = %q, %v", text, e.Text, ok)
		}
	}

	c.Add(key("a"), Entry{Text: "A2"}) // replaces, without growing
	c.Add(key("d"), Entry{Text: "D"})
	if e, ok := c.Get(key("a")); !ok || e.Text != "A2" {
		t.Errorf("a = %q, %v", e.Text, ok)
	}
	if _, ok := c.Get(key("c")); ok {
		t.Error("c was kept over a, replaced since")
	}

	c.Remove(key("a"))
	if _, ok := c.Get(key("a")); ok {
		t.Error("a was kept after its removal")
	}
}
