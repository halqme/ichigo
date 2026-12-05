package app

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"ichigo/internal/config"
)

func TestEveryActionIsListed(t *testing.T) {
	var ids []string
	for _, a := range shortcutActions() {
		if a.title == "" || a.run == nil {
			t.Errorf("action %q has no title or function", a.id)
		}
		ids = append(ids, a.id)
	}
	slices.Sort(ids)
	if want := config.Actions(); !slices.Equal(ids, want) {
		t.Errorf("settings list %v, want the actions %v", ids, want)
	}
}

func TestRecordedShortcutIsWhatSettingsKeep(t *testing.T) {
	for _, tc := range []struct {
		mods ui.Modifiers
		key  ui.Key
		want string
	}{
		{ui.Super | ui.Shift | ui.Alt, ui.KeyT, "Alt+Shift+Cmd+T"},
		{ui.Ctrl, ui.Key7, "Ctrl+7"},
		{0, ui.KeyF10, "F10"},
		{ui.Alt, ui.KeySpace, "Alt+Space"},
		{ui.Super, ui.KeyComma, "Cmd+,"},
	} {
		got := recordedShortcut(tc.mods, tc.key)
		if got != tc.want {
			t.Errorf("recordedShortcut(%v, %v) = %q, want %q", tc.mods, tc.key, got, tc.want)
		}
		if norm, err := config.NormalizeShortcut(got); err != nil || norm != got {
			t.Errorf("settings keep %q as %q, %v", got, norm, err)
		}
	}
	if got := recordedShortcut(ui.Super, ui.KeyContextMenu); got != "" {
		t.Errorf("recorded a key shortcuts cannot have: %q", got)
	}
}

func TestShortcutText(t *testing.T) {
	for acc, want := range map[string]string{
		"Alt+Shift+Cmd+T":      "⌥⇧⌘T",
		"Ctrl+Alt+Shift+Cmd+K": "⌃⌥⇧⌘K",
		"Cmd+Plus":             "⌘+",
		"Alt+Enter":            "⌥↩",
		"F5":                   "F5",
	} {
		if got := shortcutText(acc); got != want {
			t.Errorf("shortcutText(%q) = %q, want %q", acc, got, want)
		}
	}
}
