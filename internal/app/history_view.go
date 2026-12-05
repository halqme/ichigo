package app

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"ichigo/internal/history"
	"ichigo/internal/plamo"
	"ichigo/internal/translation"
)

// historyWindow is the window of the history: the entries the search
// finds, newest first, to open again in the main window.
type historyWindow struct {
	win   *mygo.Window
	query string
	// shown are the entries the query finds, keys[i] shown[i]'s key.
	shown []history.Entry
	keys  []translation.Key
	// total counts the entries, found or not.
	total int
	// stale is set when the history or the query changed since the
	// search.
	stale bool
	list  ui.ListState
	row   int
}

// showHistory opens the history window, or brings it to the front.
func (s *session) showHistory() {
	h := &s.historyWin
	if h.win != nil {
		h.win.Restore()
		h.win.Focus()
		return
	}
	h.query, h.list, h.row, h.stale = "", ui.ListState{}, -1, true
	h.win = mygo.NewWindow(mygo.WindowOptions{
		Title:                "履歴",
		Width:                560,
		Height:               620,
		MinWidth:             420,
		MinHeight:            300,
		StateKey:             "history",
		Content:              ui.View(s.historyView),
		TitleBarStyle:        mygo.TitleBarHidden,
		TrafficLightPosition: &mygo.Point{X: 18, Y: (toolbarHeight - 14) / 2},
	})
	h.win.OnClosed(func() { h.win, h.shown, h.keys = nil, nil, nil })
	h.win.Focus()
}

// findHistory shows the entries holding the query in their text or its
// translation, ignoring case.
func (s *session) findHistory() {
	h := &s.historyWin
	h.shown, h.keys, h.stale = h.shown[:0], h.keys[:0], false
	q := strings.ToLower(strings.TrimSpace(h.query))
	entries := s.history.Entries()
	h.total = len(entries)
	for _, e := range entries {
		if q == "" || strings.Contains(strings.ToLower(e.Request.Text), q) || strings.Contains(strings.ToLower(e.Translation), q) {
			h.shown, h.keys = append(h.shown, e), append(h.keys, e.Request.Key())
		}
	}
}

// historyView is the history window's: a toolbar with the search, the
// entries, and a bar under them.
func (s *session) historyView(c *ui.Context) {
	t := c.Theme()
	h := &s.historyWin
	if h.stale {
		s.findHistory()
	}
	bar := c.TitleBar()
	ui.Column(c).Fill().AlignItems(ui.Stretch).Children(func() {
		ui.Row(c).Height(max(bar.Height, toolbarHeight)).Padding(0, bar.Right+12, 0, bar.Left+12).
			Gap(8).AlignItems(ui.Center).DragWindow().Children(func() {
			ui.Text(c, "履歴").FontSize(15).Bold()
			ui.Spacer(c)
			if ui.SearchField(c, &h.query).Label("履歴を検索").Width(220).Changed() {
				h.row, h.stale = -1, true
			}
		})
		ui.Divider(c)
		s.historyList(c, t)
		ui.Divider(c)
		ui.Row(c).Padding(8, 12).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Textf(c, "%d 件", len(h.shown)).TextColor(t.TextMuted)
			ui.Spacer(c)
			if ui.Button(c, "すべて消去…").Disabled(h.total == 0).Clicked() {
				s.confirmClearHistory()
			}
		})
	})
}

func (s *session) historyList(c *ui.Context, t *ui.Theme) {
	h := &s.historyWin
	h.list.Key = func(i int) any { return h.keys[i] }
	h.list.Label = func(i int) string { return preview(h.shown[i].Request.Text) }
	h.list.Selected = &h.row
	opened, deleted := -1, -1
	list := ui.List(c, &h.list, len(h.shown), func(i int) {
		e := h.shown[i]
		row := ui.Row(c).Padding(8, 12).Gap(12).AlignItems(ui.Start).FillWidth().ContextMenu(func(m *ui.Menu) {
			if m.Item("開く").Chosen() {
				opened = i
			}
			m.Separator()
			if m.Item("削除").Chosen() {
				deleted = i
			}
		})
		if row.RowClicked() {
			opened = i
		}
		row.Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
				ui.Text(c, preview(e.Request.Text)).MaxLines(1)
				ui.Text(c, preview(e.Translation)).TextColor(t.TextMuted).MaxLines(1)
			})
			ui.Column(c).Gap(2).AlignItems(ui.End).Children(func() {
				ui.Text(c, formatTime(e.Time, time.Now())).FontSize(12).TextColor(t.TextMuted)
				ui.Text(c, direction(e.Request.Options)).FontSize(12).TextColor(t.TextMuted)
			})
		})
	}).Grow(1).Children(func() {
		if len(h.shown) > 0 {
			return
		}
		note := "履歴はありません"
		if strings.TrimSpace(h.query) != "" {
			note = "見つかりません"
		}
		ui.Text(c, note).TextColor(t.TextMuted).Padding(24).AlignSelf(ui.Center)
	})
	if list.Submitted() && h.row >= 0 {
		opened = h.row
	}
	if (list.Shortcut(0, ui.KeyBackspace) || list.Shortcut(0, ui.KeyDelete)) && h.row >= 0 {
		deleted = h.row
	}
	switch {
	case deleted >= 0:
		s.deleteEntry(h.keys[deleted])
	case opened >= 0:
		s.openEntry(h.shown[opened])
	}
}

// confirmClearHistory asks before forgetting every entry.
func (s *session) confirmClearHistory() {
	win := s.historyWin.win
	go func() {
		res, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent:             win,
			Type:               mygo.MessageWarning,
			Message:            "履歴をすべて消去しますか？",
			Detail:             "この操作は取り消せません。",
			Buttons:            []string{"消去", "キャンセル"},
			CancelButton:       1,
			DestructiveButtons: []int{0},
		})
		if err == nil && res.Button == 0 {
			s.update(s.clearHistory)
		}
	}()
}

// preview is the start of text on one line.
func preview(text string) string {
	n := 0
	for i := range text {
		if n == 200 {
			text = text[:i]
			break
		}
		n++
	}
	return strings.Join(strings.Fields(text), " ")
}

// formatTime tells when t was, as of now: the time today, the day this
// year, and the date before.
func formatTime(t, now time.Time) string {
	t = t.In(now.Location())
	y, m, d := t.Date()
	ny, nm, nd := now.Date()
	switch {
	case y == ny && m == nm && d == nd:
		return t.Format("15:04")
	case y == ny:
		return fmt.Sprintf("%d月%d日", m, d)
	}
	return fmt.Sprintf("%d年%d月%d日", y, m, d)
}

// direction names the languages of a translation, as the toolbar does.
func direction(o plamo.Options) string {
	if o.TargetLang == "auto" {
		return "日⇄英"
	}
	from := "自動"
	if o.SourceLang != "" {
		from = languageName(o.SourceLang)
	}
	return from + " → " + languageName(o.TargetLang)
}

func languageName(code string) string {
	if i := slices.IndexFunc(languages, func(l language) bool { return l.code == code }); i >= 0 {
		return languages[i].name
	}
	return code
}
