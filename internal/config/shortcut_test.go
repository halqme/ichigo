package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNormalizeShortcut(t *testing.T) {
	for in, want := range map[string]string{
		"":                       "",
		"  ":                     "",
		"CmdOrCtrl+Shift+Alt+T":  "Alt+Shift+Cmd+T",
		"command+option+t":       "Alt+Cmd+T",
		"Super+Control+space":    "Ctrl+Cmd+Space",
		"Cmd+Shift+Cmd+k":        "Shift+Cmd+K",
		"Alt+Return":             "Alt+Enter",
		"Ctrl+,":                 "Ctrl+,",
		"Cmd++":                  "Cmd+Plus",
		"f5":                     "F5",
		"Shift+F12":              "Shift+F12",
		" Ctrl + Alt + Escape  ": "Ctrl+Alt+Escape",
	} {
		got, err := NormalizeShortcut(in)
		if err != nil || got != want {
			t.Errorf("NormalizeShortcut(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{
		"T",           // types text
		"Shift+T",     // types text
		"Hyper+T",     // no such modifier
		"Cmd+",        // no key
		"Cmd+Shift",   // no key
		"Cmd+F25",     // no such key
		"Cmd+Unknown", // no such key
	} {
		if got, err := NormalizeShortcut(bad); err == nil {
			t.Errorf("NormalizeShortcut(%q) = %q, want an error", bad, got)
		}
	}
}

func TestShortcutsDefaultAndNone(t *testing.T) {
	for action, want := range map[string]string{
		TranslateClipboard: "Alt+Shift+Cmd+T",
		QuickTranslate:     "Alt+Shift+Cmd+Y",
	} {
		if got := Default().Shortcuts[action]; got != want {
			t.Errorf("default shortcut of %s = %q, want %q", action, got, want)
		}
	}

	s, err := Settings{ServerURL: "x:1", Shortcuts: map[string]string{
		TranslateClipboard: "",
		"removedAction":    "Cmd+K",
	}}.normalize()
	if err != nil {
		t.Fatal(err)
	}
	if acc, ok := s.Shortcuts[TranslateClipboard]; !ok || acc != "" {
		t.Errorf("a shortcut set to none became %q", acc)
	}
	if _, ok := s.Shortcuts["removedAction"]; ok {
		t.Error("kept the shortcut of an action there is not")
	}

	if _, err := (Settings{ServerURL: "x:1", Shortcuts: map[string]string{TranslateClipboard: "K"}}).normalize(); err == nil {
		t.Error("accepted a shortcut without a modifier")
	}
}

func TestShortcutsCannotBeShared(t *testing.T) {
	saved := defaultShortcuts
	t.Cleanup(func() { defaultShortcuts = saved })
	defaultShortcuts = map[string]string{"a": "Cmd+Shift+K", "b": ""}

	if _, err := (Settings{ServerURL: "x:1", Shortcuts: map[string]string{"b": "shift+command+k"}}).normalize(); err == nil {
		t.Error("two actions share a shortcut")
	}
	if s, err := (Settings{ServerURL: "x:1", Shortcuts: map[string]string{"a": ""}}).normalize(); err != nil || s.Shortcuts["a"] != "" || s.Shortcuts["b"] != "" {
		t.Errorf("actions without a shortcut: %v, %v", s.Shortcuts, err)
	}
}

func TestShortcutsPersist(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	// A file from before shortcuts could be set has the default.
	if err := os.WriteFile(path, []byte(`{"serverURL": "http://h:1"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	cur := st.Get()
	if cur.Shortcuts[TranslateClipboard] != "Alt+Shift+Cmd+T" {
		t.Errorf("loaded %v", cur.Shortcuts)
	}

	next := cur.WithShortcut(TranslateClipboard, "ctrl+option+j")
	if cur.Shortcuts[TranslateClipboard] != "Alt+Shift+Cmd+T" {
		t.Error("WithShortcut changed the settings it was called on")
	}
	if _, err := st.Set(next); err != nil {
		t.Fatal(err)
	}
	st.Get().Shortcuts[TranslateClipboard] = "Cmd+X" // a copy
	if got := st.Get().Shortcuts[TranslateClipboard]; got != "Ctrl+Alt+J" {
		t.Errorf("stored %q", got)
	}
	again, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := again.Get().Shortcuts[TranslateClipboard]; got != "Ctrl+Alt+J" {
		t.Errorf("reloaded %q", got)
	}

	if _, err := st.Set(cur.WithShortcut(TranslateClipboard, "")); err != nil {
		t.Fatal(err)
	}
	again, err = Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if acc, ok := again.Get().Shortcuts[TranslateClipboard]; !ok || acc != "" {
		t.Errorf("no shortcut reloaded as %q", acc)
	}
}
