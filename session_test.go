package main

import (
	"path/filepath"
	"testing"
)

func testSession(t *testing.T) *session {
	t.Helper()
	store, err := LoadSettings(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	s := newSession(store)
	s.settings.AutoTranslate = false
	return s
}

func TestTypedKeepsTheLatestText(t *testing.T) {
	s := testSession(t)
	s.typed(2, "ab")
	s.typed(1, "a") // sent before, arrived after
	if s.input != "ab" {
		t.Errorf("input = %q, want the later text", s.input)
	}
	s.typed(3, "abc")
	if s.input != "abc" {
		t.Errorf("input = %q", s.input)
	}
}
