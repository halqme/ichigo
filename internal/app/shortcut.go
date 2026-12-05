package app

import (
	"log"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"ichigo/internal/config"
	"ichigo/internal/history"
)

type shortcutAction struct {
	id    string
	title string
	run   func(*session)
}

func shortcutActions() []shortcutAction {
	return []shortcutAction{
		{config.TranslateClipboard, "クリップボードを翻訳", (*session).translateClipboard},
		{config.QuickTranslate, "クイック翻訳", func(s *session) { s.quick.toggle() }},
		{config.TranslateSelection, "選択中のテキストを翻訳", (*session).translateSelection},
	}
}

// registerShortcuts must run once the app is ready.
func (s *session) registerShortcuts() {
	for _, a := range shortcutActions() {
		delete(s.shortcutErrs, a.id)
		if acc := s.settings.Shortcuts[a.id]; !s.registerShortcut(a, acc) {
			s.shortcutErrs[a.id] = notRegistered(acc)
		}
	}
}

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

func notRegistered(acc string) string {
	return shortcutText(acc) + " を登録できません。ほかのアプリと重なっている可能性があります"
}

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

// The app's shortcuts are off while recording, so that their keys come to
// the settings, rather than run them.
func (s *session) startRecording(a shortcutAction) {
	if s.recording == "" {
		mygo.GlobalShortcut.UnregisterAll()
	}
	s.recording, s.recordingFocused = a.id, false
	delete(s.shortcutErrs, a.id)
}

func (s *session) stopRecording() {
	if s.recording == "" {
		return
	}
	s.recording = ""
	s.registerShortcuts()
}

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
	s.showText(text, history.Clipboard)
}
