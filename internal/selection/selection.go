// Package selection reads the text selected in the app in front, through
// the accessibility API, without the clipboard.
package selection

import "errors"

var (
	// ErrNotTrusted is returned when the app lacks the Accessibility
	// permission, which reading other apps needs.
	ErrNotTrusted = errors.New("selection: the app lacks the Accessibility permission")
	// ErrNotExposed is returned when the app in front tells no selected
	// text: nothing has the focus, or what has it keeps its selection to
	// itself, as some Electron apps and web views do.
	ErrNotExposed = errors.New("selection: the app in front tells no selected text")
)

// Reader reads the selection of the app in front.
type Reader struct{}

// SelectedText returns the text selected in the element that has the
// focus in the app in front, "" when nothing is selected there. It may
// wait for that app up to a second, so it is not for the main thread,
// whose app would not answer while it waits. It returns
// errors.ErrUnsupported where the system has no such API.
func (Reader) SelectedText() (string, error) { return selectedText() }
