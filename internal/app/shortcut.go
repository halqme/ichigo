package app

import (
	"log"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"ichigo/internal/config"
)

// shortcutAction is what a global shortcut runs, from any app.
type shortcutAction struct {
	// id is its key in config.Settings.Shortcuts.
	id    string
	title string
	run   func(*session)
}

// shortcutActions are the actions of config.Actions, as the settings list
// them. It is a function, as the actions refer back to it through the
// views they show.
func shortcutActions() []shortcutAction {
	return []shortcutAction{
		{config.TranslateClipboard, "クリップボードを翻訳", (*session).translateClipboard},
		{config.QuickTranslate, "クイック翻訳", func(s *session) { s.quick.toggle() }},
	}
}

// registerShortcuts registers the shortcuts of the settings. The app runs
// without one it cannot register, and the settings tell it. It must run
// once the app is ready.
func (s *session) registerShortcuts() {
	for _, a := range shortcutActions() {
		delete(s.shortcutErrs, a.id)
		if acc := s.settings.Shortcuts[a.id]; !s.registerShortcut(a, acc) {
			s.shortcutErrs[a.id] = notRegistered(acc)
		}
	}
}

// registerShortcut registers acc to run a, reporting whether it could;
// "" registers nothing.
func (s *session) registerShortcut(a shortcutAction, acc string) bool {
	if acc == "" {
		return true
	}
	err := mygo.GlobalShortcut.RegisterWith(acc, mygo.GlobalShortcutOptions{
		Description: a.title,
	}, func() { a.run(s) })
	if err != nil {
		log.Printf("cannot register the shortcut %s: %v", acc, err)
		return false
	}
	return true
}

// notRegistered says that acc could not be registered.
func notRegistered(acc string) string {
	return shortcutText(acc) + " を登録できません。ほかのアプリと重なっている可能性があります"
}

// setShortcut gives a the shortcut acc, "" for none, at once and across
// launches. When another action has acc, or it cannot be registered or
// saved, a keeps its shortcut and the settings tell why.
func (s *session) setShortcut(a shortcutAction, acc string) {
	old := s.settings.Shortcuts[a.id]
	if acc == old {
		return
	}
	if acc != "" {
		for _, other := range shortcutActions() {
			if other.id != a.id && s.settings.Shortcuts[other.id] == acc {
				s.shortcutErrs[a.id] = "「" + other.title + "」と重なっています"
				return
			}
		}
	}
	if old != "" {
		mygo.GlobalShortcut.Unregister(old)
	}
	if !s.registerShortcut(a, acc) {
		s.registerShortcut(a, old)
		s.shortcutErrs[a.id] = notRegistered(acc)
		return
	}
	stored, err := s.store.Set(s.settings.WithShortcut(a.id, acc))
	if err != nil {
		if acc != "" {
			mygo.GlobalShortcut.Unregister(acc)
		}
		s.registerShortcut(a, old)
		s.shortcutErrs[a.id] = err.Error()
		return
	}
	s.settings = stored
	delete(s.shortcutErrs, a.id)
}

// startRecording has the settings take the next keys pressed as the
// shortcut of a. The app's shortcuts are off meanwhile, so that their keys
// come to the settings, rather than run them.
func (s *session) startRecording(a shortcutAction) {
	if s.recording == "" {
		mygo.GlobalShortcut.UnregisterAll()
	}
	s.recording, s.recordingFocused = a.id, false
	delete(s.shortcutErrs, a.id)
}

// stopRecording turns the app's shortcuts on again.
func (s *session) stopRecording() {
	if s.recording == "" {
		return
	}
	s.recording = ""
	s.registerShortcuts()
}

// recordKey takes a key pressed while recording the shortcut of a: Escape
// stops recording, Backspace and Delete remove the shortcut, and a key
// with Control, Option or Command becomes it.
func (s *session) recordKey(a shortcutAction, mods ui.Modifiers, key ui.Key) {
	if mods == 0 {
		switch key {
		case ui.KeyEscape:
			s.stopRecording()
			return
		case ui.KeyBackspace, ui.KeyDelete:
			s.stopRecording()
			s.setShortcut(a, "")
			return
		}
	}
	acc := recordedShortcut(mods, key)
	if acc == "" {
		s.shortcutErrs[a.id] = "このキーは使えません"
		return
	}
	acc, err := config.NormalizeShortcut(acc)
	if err != nil {
		s.shortcutErrs[a.id] = "⌃、⌥、⌘ のいずれかと組み合わせてください"
		return
	}
	s.stopRecording()
	s.setShortcut(a, acc)
}

// recordedShortcut writes key with mods held as an accelerator, "" for a
// key that shortcuts cannot have.
func recordedShortcut(mods ui.Modifiers, key ui.Key) string {
	name := keyNames[key]
	switch {
	case key >= ui.KeyA && key <= ui.KeyZ:
		name = string(rune('A' + key - ui.KeyA))
	case key >= ui.Key0 && key <= ui.Key9:
		name = string(rune('0' + key - ui.Key0))
	case key >= ui.KeyF1 && key <= ui.KeyF12:
		name = "F" + strconv.Itoa(int(key-ui.KeyF1)+1)
	}
	if name == "" {
		return ""
	}
	var b strings.Builder
	for _, m := range []struct {
		mod  ui.Modifiers
		name string
	}{{ui.Ctrl, "Ctrl"}, {ui.Alt, "Alt"}, {ui.Shift, "Shift"}, {ui.Super, "Cmd"}} {
		if mods&m.mod != 0 {
			b.WriteString(m.name + "+")
		}
	}
	return b.String() + name
}

// keyNames are the keys that are no letter, digit or function key, as
// accelerators name them.
var keyNames = map[ui.Key]string{
	ui.KeyEnter: "Enter", ui.KeyTab: "Tab", ui.KeySpace: "Space",
	ui.KeyBackspace: "Backspace", ui.KeyDelete: "Delete", ui.KeyEscape: "Escape",
	ui.KeyHome: "Home", ui.KeyEnd: "End", ui.KeyPageUp: "PageUp", ui.KeyPageDown: "PageDown",
	ui.KeyLeft: "Left", ui.KeyRight: "Right", ui.KeyUp: "Up", ui.KeyDown: "Down",
	ui.KeyMinus: "-", ui.KeyEqual: "=", ui.KeyComma: ",", ui.KeyPeriod: ".",
	ui.KeySlash: "/", ui.KeySemicolon: ";", ui.KeyQuote: "'",
	ui.KeyBracketLeft: "[", ui.KeyBracketRight: "]", ui.KeyBackslash: "\\",
	ui.KeyBackquote: "`",
}

// shortcutText writes an accelerator as macOS's menus do: "⌥⇧⌘T".
func shortcutText(acc string) string {
	parts := strings.Split(acc, "+")
	var b strings.Builder
	for _, m := range parts[:len(parts)-1] {
		b.WriteString(modifierSymbols[m])
	}
	key := parts[len(parts)-1]
	if sym, ok := keySymbols[key]; ok {
		key = sym
	}
	b.WriteString(key)
	return b.String()
}

var modifierSymbols = map[string]string{"Ctrl": "⌃", "Alt": "⌥", "Shift": "⇧", "Cmd": "⌘"}

var keySymbols = map[string]string{
	"Enter": "↩", "Tab": "⇥", "Space": "Space", "Backspace": "⌫", "Delete": "⌦",
	"Escape": "⎋", "Home": "↖", "End": "↘", "PageUp": "⇞", "PageDown": "⇟",
	"Left": "←", "Right": "→", "Up": "↑", "Down": "↓", "Plus": "+",
}

// translateClipboard shows the clipboard's text and translates it. An
// empty clipboard, or one without text, does nothing.
func (s *session) translateClipboard() {
	text := mygo.Clipboard.ReadText()
	if strings.TrimSpace(text) == "" {
		return
	}
	s.showText(text)
}
