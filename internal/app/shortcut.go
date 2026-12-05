package app

import (
	"log"
	"strings"

	"github.com/egoist/mygo"
)

// translateShortcut translates the clipboard from any app.
const translateShortcut = "CmdOrCtrl+Shift+Alt+T"

// registerShortcut registers the shortcut that translates the clipboard.
// The app runs without it, so a failure is only logged. It must run once
// the app is ready.
func (s *session) registerShortcut() {
	err := mygo.GlobalShortcut.RegisterWith(translateShortcut, mygo.GlobalShortcutOptions{
		Description: "Translate the clipboard",
	}, s.translateClipboard)
	if err != nil {
		log.Printf("cannot register the shortcut %s: %v", translateShortcut, err)
	}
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
