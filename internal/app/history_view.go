package app

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"ichigo/internal/history"
	"ichigo/internal/plamo"
	"ichigo/internal/translation"
)

type historyWindow struct {
	win   *mygo.Window
	query string
	shown []shownEntry
	// found changes as shown does.
	found ui.Signal[int]
	total int
	stale bool
	// chosen is the key of the entry chosen in the list, the zero key for none.
	chosen ui.Signal[translation.Key]
}

func (s *session) showHistory() {
	h := &s.historyWin
	if h.win != nil {
		h.win.Restore()
		h.win.Focus()
		return
	}
	h.query = ""
	h.chosen.Set(translation.Key{})
	s.findHistory()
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
	h.win.OnClosed(func() { h.win, h.shown = nil, nil })
	h.win.Focus()
}

func (s *session) findHistory() {
	h := &s.historyWin
	h.shown, h.stale = nil, false
	q := strings.ToLower(strings.TrimSpace(h.query))
	entries := s.history.Entries()
	h.total = len(entries)
	for _, e := range entries {
		if q == "" || strings.Contains(strings.ToLower(e.Request.Text), q) || strings.Contains(strings.ToLower(e.Translation), q) {
			h.shown = append(h.shown, shownEntry{e.Request.Key(), e})
		}
	}
	h.found.Update(func(n int) int { return n + 1 })
}

func (s *session) historyView() {
	h := &s.historyWin
	ui.Column().Style(fill, style.Align(style.Stretch)).Children(func() {
		ui.Row().Style(inTitleBar(), style.Gap(8), style.Align(style.Center)).DragWindow().Children(func() {
			ui.Text("履歴").Style(style.FontSize(15), style.FontWeight(style.Bold))
			ui.Spacer()
			query, typed := edit(s, func() string { return h.query }, func(query string) {
				h.query, h.stale = query, true
				h.chosen.Set(translation.Key{})
			})
			ui.SearchField(query).OnChange(typed).Label("履歴を検索").Style(style.Width(220))
		})
		ui.Divider()
		ui.Show(func() bool { return len(h.entries()) > 0 }, s.historyList, func() {
			ui.Text(follow(s, func() string {
				if strings.TrimSpace(h.query) != "" {
					return "見つかりません"
				}
				return "履歴はありません"
			})).Style(muted, style.Padding(24), style.Grow(1), style.AlignSelf(style.Center))
		})
		ui.Divider()
		ui.Row().Style(style.Padding(8, 12), style.Gap(8), style.Align(style.Center)).Children(func() {
			ui.Text(func() string { return fmt.Sprintf("%d 件", len(h.entries())) }).Style(muted)
			ui.Spacer()
			ui.Button("すべて消去…").Disabled(follow(s, func() bool { return h.total == 0 })).OnClick(s.confirmClearHistory)
		})
	})
}

// entries are the entries shown, for a binding to follow.
func (h *historyWindow) entries() []shownEntry {
	h.found.Get()
	return h.shown
}

func (s *session) historyList() {
	h := &s.historyWin
	small := style.Of(style.FontSize(12), muted)
	list := ui.List(h.entries, func(e shownEntry) translation.Key { return e.key }, func(e shownEntry, _ ui.ListRow) {
		open := s.act(func() { s.openEntry(e.Entry) })
		ui.Row().Style(style.Padding(8, 12), style.Gap(12), style.Align(style.Start), style.Width(style.Fill)).
			OnClick(open).
			ContextMenu(func(m *ui.Menu) {
				m.Item("開く").OnClick(open)
				m.Separator()
				m.Item("削除").OnClick(s.act(func() { s.deleteEntry(e.key) }))
			}).
			Children(func() {
				ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
					ui.Text(preview(e.Request.Text)).Style(style.MaxLines(1))
					ui.Text(preview(e.Translation)).Style(muted, style.MaxLines(1))
				})
				ui.Column().Style(style.Gap(2), style.Align(style.End)).Children(func() {
					ui.Text(formatTime(e.Time, time.Now())).Style(small)
					ui.Text(direction(e.Request.Options)).Style(small)
				})
			})
	}).Select(&h.chosen).
		RowLabel(func(e shownEntry) string { return preview(e.Request.Text) }).
		OnActivate(func(e shownEntry) { s.act(func() { s.openEntry(e.Entry) })() }).
		Style(style.Grow(1))
	list.OnKey(func(ev ui.KeyEvent) bool {
		k := h.chosen.Peek()
		if ev.Mods != 0 || ev.Key != ui.KeyBackspace && ev.Key != ui.KeyDelete || k == (translation.Key{}) {
			return false
		}
		s.act(func() { s.deleteEntry(k) })()
		return true
	})
}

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

type shownEntry struct {
	key translation.Key
	history.Entry
}
