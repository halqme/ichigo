package app

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"ichigo/internal/history"
)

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
	field *ui.TextAreaElement // nil until the view is made, as it first shows
	// quitting is set while the app quits, when the panel closes rather
	// than hides.
	quitting bool
}

func newQuickPanel(s *session) *quickPanel {
	p := &quickPanel{s: s}
	p.tr = newTranslator(&s.settings, s.cache, s.redraw)
	p.tr.from, p.tr.onFinished = history.Quick, s.record
	return p
}

// toggle shows the panel with the clipboard's text, or hides it.
func (p *quickPanel) toggle() {
	if p.win != nil && p.win.IsVisible() {
		p.win.Hide()
		return
	}
	p.showText(mygo.Clipboard.ReadText(), history.Quick)
}

// showText shows the panel by the pointer with text, which came from
// from, in place of its input, and translates it.
func (p *quickPanel) showText(text string, from history.Origin) {
	if p.win == nil {
		p.create()
	}
	p.tr.show(text, from)
	cursor := mygo.Screen.CursorScreenPoint()
	w, h := p.win.Size()
	at := panelOrigin(cursor, w, h, mygo.Screen.DisplayNearestPoint(cursor).WorkArea)
	p.win.SetPosition(at.X, at.Y)
	if p.field != nil {
		ui.Flush()
		p.selectInput()
		p.field.Focus()
	}
	p.win.Show()
}

// selectInput selects the text, for typing to replace it.
func (p *quickPanel) selectInput() {
	p.field.SetTextSelection(0, len(p.tr.input))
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

func (p *quickPanel) view() {
	s, tr := p.s, p.tr
	c := ui.Current()
	panelBackground()
	ui.Shortcut(ui.Cmd, ui.KeyEnter, s.act(tr.translate))
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyEnter, s.act(tr.retranslate))
	ui.Column().Style(fill, style.Padding(12), style.Gap(10), style.Align(style.Stretch)).Children(func() {
		input, typed := edit(s, func() string { return tr.input }, func(text string) {
			tr.input, tr.from = text, history.Quick
			tr.schedule()
		})
		p.field = ui.TextArea(input).Placeholder("テキストを入力")
		p.field.OnChange(typed).Label("原文").Style(style.Height(84)).AutoFocus()
		p.selectInput()
		ui.ScrollView().Style(style.Grow(1), style.Padding(10, 12), style.Radius(8), style.Background(style.Palette.Surface)).Label("訳文").Children(func() {
			empty := func() bool { return tr.output == "" && tr.running == nil }
			ui.Show(follow(s, empty), func() {
				ui.Text("翻訳").Style(muted)
			}, func() {
				ui.Text(follow(s, func() string { return tr.output })).Style(style.TextColor(follow(s, func() style.Color {
					if tr.stale {
						return style.Palette.TextMuted
					}
					return style.Palette.Text
				}))).Selectable()
			})
		})
		ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
			s.progress(tr, 1)
			ui.Spacer()
			ui.Button("メインウィンドウで開く").OnClick(p.openInMain)
			copyButton(s, c, ui.PrimaryButton("コピー"), tr)
		})
	})
}

// panelBackground lets the material of a panel show through, where there
// is one.
func panelBackground() {
	c := ui.Current()
	vibrancy := c.Vibrancy()
	c.Root().Style(style.Background(func() style.Color {
		if vibrancy.Get() {
			return style.Transparent
		}
		return style.Palette.Background
	}))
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
