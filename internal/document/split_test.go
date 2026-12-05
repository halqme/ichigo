package document

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func join(pieces []Piece) string {
	var b strings.Builder
	for _, p := range pieces {
		b.WriteString(p.Lead + p.Body + p.Trail)
	}
	return b.String()
}

func TestSplit(t *testing.T) {
	long := strings.Repeat("これは文です。", 40) // 280 runes, no line break
	for _, text := range []string{
		"",
		"Hello.",
		"  Hello.\n\n",
		"一段落目。\n\n二段落目。\n",
		"a\nb\nc\nd\ne\n",
		long,
		"head\n" + long + "\n\ntail",
		strings.Repeat("x", 250),
	} {
		pieces := Split(text, 100)
		if got := join(pieces); got != text {
			t.Errorf("Split(%q) joins back to %q", text, got)
		}
		for _, p := range pieces {
			if n := utf8.RuneCountInString(p.Body); n > 100 {
				t.Errorf("piece of %d runes: %q", n, p.Body)
			}
			if strings.TrimSpace(p.Body) != p.Body {
				t.Errorf("body not trimmed: %q", p.Body)
			}
		}
	}
	// Sentences of a long line stay whole.
	for _, p := range Split(long, 100) {
		if !strings.HasSuffix(p.Body, "。") {
			t.Errorf("cut inside a sentence: %q", p.Body)
		}
	}
	// Short lines are sent together.
	if n := len(Split("a\nb\nc\n", 100)); n != 1 {
		t.Errorf("short lines in %d pieces", n)
	}
}
