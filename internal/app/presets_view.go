package app

import (
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"ichigo/internal/plamo"
)

// presetsPane is the settings' pane of the presets: which one translations
// use, and its name, glossary and context, saved as they are edited.
func (s *session) presetsPane() {
	group(func() {
		label("プリセット")
		s.presetPopUp()
		ui.Button("⋯").Label("操作").Menu(func(m *ui.Menu) {
			m.Item("新規").OnClick(s.act(s.newPreset))
			m.Item("複製").OnClick(s.act(s.duplicatePreset))
			m.Item("削除").Disabled(len(s.settings.Presets) < 2).OnClick(s.act(s.deletePreset))
			m.Separator()
			m.Item("読み込む…").OnClick(s.importPresets)
			m.Item("書き出す…").OnClick(s.exportPreset)
		})
	}, func() {
		ui.Text("名前").Style(style.Width(60))
		name, typed := edit(s, func() string { return s.presetName }, func(name string) { s.presetName = name })
		rename := s.act(s.renamePreset)
		ui.TextInput(name).OnSubmit(rename).OnChange(typed).OnFocus(func(focused bool) {
			if !focused {
				rename()
			}
		}).Label("プリセットの名前").Style(style.Grow(1))
	})

	groupTitle("用語集")
	groupBox(func() {
		ui.For(follow(s, func() []int {
			rows := make([]int, len(s.glossary))
			for i := range rows {
				rows[i] = i
			}
			return rows
		}), func(i int) int { return i }, func(i int) {
			groupRow(func() {
				s.termInput(i, "原語", func(t *plamo.Term) *string { return &t.Source })
				ui.Text("→").Style(muted)
				s.termInput(i, "訳語", func(t *plamo.Term) *string { return &t.Target })
				ui.Button("−").Label("削除").OnClick(s.act(func() {
					s.glossary = slices.Delete(s.glossary, i, i+1)
					s.presetEdited()
				}))
			})
			ui.Divider()
		})
		groupRow(func() {
			ui.Button("＋ 追加").OnClick(s.act(func() { s.glossary = append(s.glossary, plamo.Term{}) }))
		})
	})

	groupTitle("文脈")
	group(func() {
		context, typed := edit(s, func() string { return s.context }, func(text string) {
			s.context = text
			s.presetEdited()
		})
		ui.TextArea(context).Placeholder("例：社内向けリリースノート").Lines(4, 10).
			OnChange(typed).Label("文脈").Style(style.Grow(1))
	})
}

// termInput edits the side of the glossary's term i that part returns.
func (s *session) termInput(i int, name string, part func(*plamo.Term) *string) {
	text, typed := edit(s, func() string {
		if i >= len(s.glossary) {
			return "" // deleted, its row about to go
		}
		return *part(&s.glossary[i])
	}, func(text string) {
		*part(&s.glossary[i]) = text
		s.presetEdited()
	})
	ui.TextInput(text).Placeholder(name).OnChange(typed).Label(name).Style(style.Grow(1), style.Basis(0))
}
