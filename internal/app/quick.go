package app

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// quickShortcut shows the quick panel from any app, translating the
// clipboard, or hides it.
const quickShortcut = "CmdOrCtrl+Shift+Alt+Y"

const (
	quickWidth, quickHeight = 460, 320
	// cursorGap is the space between the pointer and the quick panel.
	cursorGap = 12
)

// quickPanel is a small panel by the pointer that translates without
// leaving the app the user is in: it floats above every app and takes the
// keyboard without bringing ichigo to the front, and hides as the user
// presses Escape or clicks elsewhere, giving the keyboard back. Its text
// and translation are its own; the settings are the session's.
type quickPanel struct {
	s     *session
	win   *mygo.Window // nil until it first shows
	tr    *translator
	field ui.Handle
	// quitting is set while the app quits, when the panel closes rather
	// than hides.
	quitting bool
}

func newQuickPanel(s *session) *quickPanel {
	p := &quickPanel{s: s}
	p.tr = newTranslator(&s.settings, s.cache, func() {
		if p.win != nil {
			p.win.Invalidate()
		}
	})
	return p
}

// registerShortcut registers quickShortcut. The app runs without it, so a
// failure is only logged. It must run once the app is ready.
func (p *quickPanel) registerShortcut() {
	err := mygo.GlobalShortcut.RegisterWith(quickShortcut, mygo.GlobalShortcutOptions{
		Description: "Translate the clipboard in a panel",
	}, p.toggle)
	if err != nil {
		log.Printf("cannot register the shortcut %s: %v", quickShortcut, err)
	}
}

// toggle shows the panel with the clipboard's text, or hides it.
func (p *quickPanel) toggle() {
	if p.win != nil && p.win.IsVisible() {
		p.win.Hide()
		return
	}
	p.showText(mygo.Clipboard.ReadText())
}

// showText shows the panel by the pointer with text in place of its
// input, and translates it.
func (p *quickPanel) showText(text string) {
	if p.win == nil {
		p.create()
	}
	// The translation of another text would show until this one starts.
	p.tr.input, p.tr.output = text, ""
	p.tr.translate()
	cursor := mygo.Screen.CursorScreenPoint()
	w, h := p.win.Size()
	at := panelOrigin(cursor, w, h, mygo.Screen.DisplayNearestPoint(cursor).WorkArea)
	p.win.SetPosition(at.X, at.Y)
	p.field.SelectAll() // typing replaces the text
	p.win.Show()
}

func (p *quickPanel) create() {
	p.win = mygo.NewWindow(mygo.WindowOptions{
		Title:         "クイック翻訳",
		Panel:         true,
		Hidden:        true,
		Frameless:     true,
		Transparent:   true,
		Vibrancy:      mygo.VibrancyPopover,
		CornerRadius:  12,
		Width:         quickWidth,
		Height:        quickHeight,
		DisableResize: true,
		Content:       ui.View(p.view),
	})
	// Hide rather than close, on Escape and as the user goes elsewhere, so
	// that it shows again at once. Quitting closes it: a panel kept open
	// would cancel the quit.
	p.win.OnClose(func(e *mygo.CloseEvent) {
		if !p.quitting {
			e.PreventDefault()
			p.win.Hide()
		}
	})
	p.win.OnBlur(p.win.Hide)
	p.win.OnHide(p.tr.stop)
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { p.quitting = true })
	mygo.App.OnQuitCanceled(func() { p.quitting = false })
}

// openInMain moves the text and its translation, running or not, to the
// main window.
func (p *quickPanel) openInMain() {
	s := p.s
	p.tr.moveTo(s.main)
	p.win.Hide()
	s.showMain()
	s.replaceInput(s.main.input)
	s.redraw()
}

func (p *quickPanel) view(c *ui.Context) {
	t, tr := c.Theme(), p.tr
	if c.Vibrancy() {
		c.Root().Background(ui.Transparent) // the material shows through
	} else {
		c.Root().Background(t.Background)
	}
	c.OnShortcut(ui.Cmd, ui.KeyEnter, tr.translate)
	c.OnShortcut(ui.Cmd|ui.Shift, ui.KeyEnter, tr.retranslate)
	ui.Column(c).Fill().Padding(12).Gap(10).AlignItems(ui.Stretch).Children(func() {
		input := ui.TextArea(c, &tr.input).Bind(&p.field).Height(84).
			Placeholder("テキストを入力").Label("原文")
		if input.Changed() {
			tr.schedule()
		}
		ui.Scroll(c).Grow(1).Padding(10, 12).Radius(8).Background(t.Surface).Label("訳文").Children(func() {
			switch {
			case tr.output == "" && tr.running == nil:
				ui.Text(c, "翻訳").TextColor(t.TextMuted)
			case tr.stale:
				ui.Text(c, tr.output).TextColor(t.TextMuted).Selectable()
			default:
				ui.Text(c, tr.output).Selectable()
			}
		})
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			switch {
			case tr.err != "":
				ui.Text(c, tr.err).TextColor(t.Danger).MaxLines(1).Shrink(1).Tooltip(tr.err)
			case tr.running != nil:
				ui.Spinner(c)
				ui.Text(c, tr.meta).TextColor(t.TextMuted)
			default:
				ui.Text(c, tr.meta).TextColor(t.TextMuted).MaxLines(1).Shrink(1)
				if tr.cached && ui.Button(c, "訳し直す").Tooltip("⇧⌘↩").Clicked() {
					tr.retranslate()
				}
			}
			ui.Spacer(c)
			if ui.Button(c, "メインウィンドウで開く").Clicked() {
				p.openInMain()
			}
			if ui.PrimaryButton(c, "コピー").Disabled(tr.running != nil || tr.output == "").Clicked() {
				mygo.Clipboard.WriteText(tr.output)
				c.Toast("コピーしました")
			}
		})
	})
}

// panelOrigin returns where the top-left corner of a panel of size w×h
// goes: just below the cursor, or above it where the area has no room
// below, and within the area otherwise.
func panelOrigin(cursor mygo.Point, w, h int, area mygo.Rectangle) mygo.Point {
	x, y := cursor.X, cursor.Y+cursorGap
	if bottom := area.Y + area.Height; y+h > bottom {
		y = cursor.Y - cursorGap - h
	}
	x = max(area.X, min(x, area.X+area.Width-w))
	y = max(area.Y, min(y, area.Y+area.Height-h))
	return mygo.Point{X: x, Y: y}
}
