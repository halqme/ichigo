package plamo

import (
	"context"
	"slices"
	"strings"
	"testing"
)

// translateDoc runs TranslateDocument against a fake model that answers
// with reply and returns the translation and the texts the model was sent.
func translateDoc(t *testing.T, text string, reply func(source string) string) (string, []string) {
	t.Helper()
	var sent []string
	c, _ := fakeServer(t, func(req map[string]any) []string {
		src := lastUser(req)
		sent = append(sent, src)
		return []string{reply(src)}
	})
	var out strings.Builder
	err := c.TranslateDocument(context.Background(), "m", text, Options{TargetLang: "ja"}, func(s string) error {
		out.WriteString(s)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out.String(), sent
}

// upper "translates" each line to upper case, as a model keeping lines would.
func upper(s string) string { return strings.ToUpper(s) }

func TestTranslateDocumentKeepsCodeAndTranslatesMermaidLabels(t *testing.T) {
	text := "# Title\n\nSee below.\n\n```go\n// a comment\nx := 1\n```\n\n```mermaid\ngraph TD\n  A[Start] -->|go| B{Valid?}\n```\nEnd.\n"
	got, sent := translateDoc(t, text, upper)
	want := "# TITLE\n\nSEE BELOW.\n\n```go\n// a comment\nx := 1\n```\n\n```mermaid\ngraph TD\n  A[START] -->|GO| B{VALID?}\n```\nEND.\n"
	if got != want {
		t.Errorf("translation =\n%s\nwant\n%s", got, want)
	}
	for _, s := range sent {
		if strings.Contains(s, "x := 1") {
			t.Errorf("code was sent to the model: %q", s)
		}
	}
	if !slices.Contains(sent, "Start\ngo\nValid?") {
		t.Errorf("labels were not sent in one request: %q", sent)
	}
}

func TestTranslateDocumentFallsBackWhenLabelLinesDoNotMatch(t *testing.T) {
	// A model that merges lines: the labels are then sent one by one.
	merge := func(s string) string { return strings.ToUpper(strings.ReplaceAll(s, "\n", " ")) }
	got, sent := translateDoc(t, "```mermaid\ngraph TD\nA[One] --> B[Two]\n```\n", merge)
	if want := "```mermaid\ngraph TD\nA[ONE] --> B[TWO]\n```\n"; got != want {
		t.Errorf("translation = %q, want %q", got, want)
	}
	if !slices.Contains(sent, "One") || !slices.Contains(sent, "Two") {
		t.Errorf("labels were not sent one by one: %q", sent)
	}
}

func TestTranslateDocumentKeepsWhitespaceAroundProse(t *testing.T) {
	got, _ := translateDoc(t, "\n  Hello.\n\n\nBye.  \n", upper)
	if got != "\n  HELLO.\n\n\nBYE.  \n" {
		t.Errorf("translation = %q", got)
	}
}

func TestAutoDirectionFollowsTheScript(t *testing.T) {
	for text, want := range map[string]string{
		"ログイン\nトークン確認\n有効":                      "ja→en",
		"`auth.verify()` でトークンを検証します。":          "ja→en",
		"The meeting has been moved to Friday.": "en→ja",
		"Use the 漢字 field.":                     "en→ja",
		"1234":                                  "en→ja",
	} {
		o := Options{TargetLang: "auto", Form: "polite"}.resolve(text)
		if got := o.SourceLang + "→" + o.TargetLang; got != want || o.Form != "" {
			t.Errorf("%q: %s (form %q), want %s", text, got, o.Form, want)
		}
	}
	if o := (Options{TargetLang: "ko"}).resolve("こんにちは"); o.TargetLang != "ko" || o.SourceLang != "" {
		t.Errorf("a chosen language changed: %+v", o)
	}
}
