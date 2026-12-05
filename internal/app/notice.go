package app

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const (
	noticeWidth, noticeHeight = 280, 44
	noticeDuration            = 1500 * time.Millisecond
)

// noticePanel says something briefly by the pointer, as the system's own
// HUDs do, and hides on its own. It takes neither the keyboard nor the
// mouse, so the app the user is in stays as it was.
type noticePanel struct {
	win  *mygo.Window // nil until it first shows
	text string
	// seq numbers the notices, so that the timer of one does not hide the
	// next.
	seq int
}

func (n *noticePanel) show(text string) {
	if n.win == nil {
		n.win = mygo.NewWindow(mygo.WindowOptions{
			Title:             "ichigo",
			Panel:             true,
			Hidden:            true,
			Frameless:         true,
			Transparent:       true,
			Vibrancy:          mygo.VibrancyHUD,
			CornerRadius:      10,
			Width:             noticeWidth,
			Height:            noticeHeight,
			DisableResize:     true,
			IgnoreMouseEvents: true,
			Content:           ui.View(n.view),
		})
	}
	n.text = text
	n.seq++
	seq := n.seq
	cursor := mygo.Screen.CursorScreenPoint()
	at := panelOrigin(cursor, noticeWidth, noticeHeight, mygo.Screen.DisplayNearestPoint(cursor).WorkArea)
	n.win.SetPosition(at.X, at.Y)
	n.win.Invalidate()
	n.win.ShowInactive()
	time.AfterFunc(noticeDuration, func() {
		mygo.RunOnMain(func() {
			if n.seq == seq {
				n.win.Hide()
			}
		})
	})
}

func (n *noticePanel) view(c *ui.Context) {
	if c.Vibrancy() {
		c.Root().Background(ui.Transparent) // the material shows through
	} else {
		c.Root().Background(c.Theme().Background)
	}
	ui.Row(c).Fill().Padding(0, 16).Center().Children(func() {
		ui.Text(c, n.text).MaxLines(1)
	})
}
