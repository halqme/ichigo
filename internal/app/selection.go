package app

import (
	"context"
	"errors"
	"log"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/permissionflow"

	"ichigo/internal/config"
	"ichigo/internal/history"
	"ichigo/internal/selection"
)

// selectionReader reads the text selected in the app in front.
type selectionReader interface {
	SelectedText() (string, error)
}

// selectionShows is what translating the selection shows: the session's
// windows, or a test's record of them.
type selectionShows interface {
	inQuick(text string, from history.Origin)
	inMain(text string, from history.Origin)
	// notice says briefly why there is nothing to translate.
	notice(message string)
	// askAccessibility says why reading the selection needs the
	// Accessibility permission, and offers to open System Settings.
	askAccessibility()
}

// translateSelection translates the text selected in the app in front, in
// the window the settings say, without the clipboard. It reads it off the
// main thread: the app in front may be slow to answer, or be this one,
// which cannot answer while its main thread waits.
func (s *session) translateSelection() {
	r := s.selection
	go func() {
		text, err := r.SelectedText()
		mygo.RunOnMain(func() { s.showSelection(text, err) })
	}()
}

// showSelection shows what reading the selection returned.
func (s *session) showSelection(text string, err error) {
	switch {
	case errors.Is(err, selection.ErrNotTrusted):
		s.shows.askAccessibility()
	case err != nil:
		if !errors.Is(err, selection.ErrNotExposed) {
			log.Printf("cannot read the selection: %v", err)
		}
		s.shows.notice("選択中のテキストを読めません")
	case strings.TrimSpace(text) == "":
		s.shows.notice("テキストが選択されていません")
	case s.settings.SelectionOutput == config.OutputMain:
		s.shows.inMain(text, history.Selection)
	default:
		s.shows.inQuick(text, history.Selection)
	}
}

// windowShows shows the selection in the session's windows.
type windowShows struct{ s *session }

func (w windowShows) inQuick(text string, from history.Origin) { w.s.quick.showText(text, from) }
func (w windowShows) inMain(text string, from history.Origin)  { w.s.showText(text, from) }
func (w windowShows) notice(message string)                    { w.s.notice.show(message) }
func (w windowShows) askAccessibility()                        { go askAccessibility() }

// askAccessibility waits for the user, so it is not for the main thread.
func askAccessibility() {
	res, err := mygo.Dialog.Message(mygo.MessageOptions{
		Type:    mygo.MessageInfo,
		Message: "「" + permissionflow.Accessibility.Title() + "」の許可が必要です",
		Detail:  "ほかのアプリで選択中のテキストを読むために使います。許可しなくても、ほかの機能は使えます。",
		Buttons: []string{"システム設定を開く", "キャンセル"},
	})
	if err != nil || res.Button != 0 {
		return
	}
	if _, err := permissionflow.Guide(context.Background(), permissionflow.Accessibility, permissionflow.GuideOptions{}); err != nil {
		log.Printf("cannot open System Settings: %v", err)
	}
}
