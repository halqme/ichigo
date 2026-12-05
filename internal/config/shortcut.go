package config

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Actions that global shortcuts run, the keys of Settings.Shortcuts.
const (
	TranslateClipboard = "translateClipboard"
	QuickTranslate     = "quickTranslate"
)

// defaultShortcuts are the actions there are and their shortcuts until the
// user changes them, "" for none.
var defaultShortcuts = map[string]string{
	TranslateClipboard: "Alt+Shift+Cmd+T",
	QuickTranslate:     "Alt+Shift+Cmd+Y",
}

// Actions returns the actions that shortcuts run, sorted.
func Actions() []string {
	return slices.Sorted(maps.Keys(defaultShortcuts))
}

type modifier struct {
	name    string
	aliases []string
}

// modifiers are the modifier keys of shortcuts, in the order macOS writes
// them (⌃⌥⇧⌘), with the names accelerators know them by.
var modifiers = []modifier{
	{"Ctrl", []string{"ctrl", "control"}},
	{"Alt", []string{"alt", "option", "altgr"}},
	{"Shift", []string{"shift"}},
	// The app's shortcuts are a Mac's, where CmdOrCtrl is Command.
	{"Cmd", []string{"cmd", "command", "super", "meta", "win", "cmdorctrl", "commandorcontrol"}},
}

// namedKeys are the keys of shortcuts that are no single character, by
// their names in lower case.
var namedKeys = map[string]string{
	"enter": "Enter", "return": "Enter", "tab": "Tab", "space": "Space",
	"backspace": "Backspace", "delete": "Delete", "del": "Delete",
	"insert": "Insert", "ins": "Insert", "escape": "Escape", "esc": "Escape",
	"up": "Up", "down": "Down", "left": "Left", "right": "Right",
	"home": "Home", "end": "End", "pageup": "PageUp", "pagedown": "PageDown",
	"plus": "Plus",
}

// NormalizeShortcut writes the accelerator acc ("CmdOrCtrl+Shift+T") as
// settings keep it: its modifiers in the order of macOS's ("Shift+Cmd+T"),
// so that two that are the same keys are the same string. "" is no
// shortcut. A shortcut needs Control, Option or Command, unless its key is
// a function key, so as not to take keys that type text.
func NormalizeShortcut(acc string) (string, error) {
	acc = strings.TrimSpace(acc)
	if acc == "" {
		return "", nil
	}
	bad := fmt.Errorf("ショートカットが不正です: %q", acc)
	parts := strings.Split(acc, "+")
	if strings.HasSuffix(acc, "++") {
		parts = append(parts[:len(parts)-2], "Plus")
	}
	var held [4]bool
	for _, p := range parts[:len(parts)-1] {
		i := slices.IndexFunc(modifiers, func(m modifier) bool {
			return slices.Contains(m.aliases, strings.ToLower(strings.TrimSpace(p)))
		})
		if i < 0 {
			return "", bad
		}
		held[i] = true
	}
	key, ok := shortcutKey(strings.TrimSpace(parts[len(parts)-1]))
	if !ok {
		return "", bad
	}
	if !held[0] && !held[1] && !held[3] && !isFunctionKey(key) {
		return "", fmt.Errorf("ショートカットには ⌃、⌥、⌘ のいずれかが必要です: %q", acc)
	}
	var b strings.Builder
	for i, m := range modifiers {
		if held[i] {
			b.WriteString(m.name)
			b.WriteByte('+')
		}
	}
	b.WriteString(key)
	return b.String(), nil
}

func shortcutKey(k string) (string, bool) {
	if r := []rune(k); len(r) == 1 && r[0] != '+' {
		return strings.ToUpper(k), true
	}
	if name, ok := namedKeys[strings.ToLower(k)]; ok {
		return name, true
	}
	if isFunctionKey(strings.ToUpper(k)) {
		return strings.ToUpper(k), true
	}
	return "", false
}

// isFunctionKey reports whether key is F1 to F24.
func isFunctionKey(key string) bool {
	n, err := strconv.Atoi(strings.TrimPrefix(key, "F"))
	return strings.HasPrefix(key, "F") && err == nil && n >= 1 && n <= 24 && key == "F"+strconv.Itoa(n)
}

// normalizeShortcuts gives every action its shortcut, the default where
// shortcuts has none, and drops what is not an action. Two actions cannot
// share a shortcut.
func normalizeShortcuts(shortcuts map[string]string) (map[string]string, error) {
	out := make(map[string]string, len(defaultShortcuts))
	by := map[string]string{}
	for _, action := range Actions() {
		acc, ok := shortcuts[action]
		if !ok {
			acc = defaultShortcuts[action]
		}
		acc, err := NormalizeShortcut(acc)
		if err != nil {
			return nil, err
		}
		if other, ok := by[acc]; ok && acc != "" {
			return nil, fmt.Errorf("%s と %s のショートカットが重なっています: %s", other, action, acc)
		}
		by[acc] = action
		out[action] = acc
	}
	return out, nil
}

// WithShortcut is s with acc as the shortcut of action, "" for none.
func (s Settings) WithShortcut(action, acc string) Settings {
	s.Shortcuts = maps.Clone(s.Shortcuts)
	if s.Shortcuts == nil {
		s.Shortcuts = map[string]string{}
	}
	s.Shortcuts[action] = acc
	return s
}
