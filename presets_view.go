package main

import (
	"slices"

	"github.com/egoist/mygo/ui"

	"ichigo/internal/plamo"
)

// presetsPane is the settings' pane of the presets: which one translations
// use, and its name, glossary and context, saved as they are edited.
func (s *session) presetsPane(c *ui.Context, t *ui.Theme) {
	group(c, t, func() {
		label(c, t, "プリセット", "")
		presets := choice{}
		for _, p := range s.settings.Presets {
			presets = presets.with(p.Name, p.Name)
		}
		active := s.settings.Preset
		if presets.show(c, &active, "プリセット", false) {
			s.choosePreset(active)
		}
		ui.Button(c, "⋯").Label("操作").Menu(func(m *ui.Menu) {
			if m.Item("新規").Chosen() {
				s.newPreset()
			}
			if m.Item("複製").Chosen() {
				s.duplicatePreset()
			}
			if m.Item("削除").Disabled(len(s.settings.Presets) < 2).Chosen() {
				s.deletePreset()
			}
			m.Separator()
			if m.Item("読み込む…").Chosen() {
				s.importPresets()
			}
			if m.Item("書き出す…").Chosen() {
				s.exportPreset()
			}
		})
	}, func() {
		ui.Text(c, "名前").Width(60)
		name := ui.TextInput(c, &s.presetName).Label("プリセットの名前").Grow(1).Bind(&s.nameField)
		focused := s.nameField.Focused(c)
		if name.Submitted() || s.nameFocused && !focused {
			s.renamePreset()
		}
		s.nameFocused = focused
	})

	groupTitle(c, "用語集")
	rows := []func(){}
	edited := false
	for i := range s.glossary {
		rows = append(rows, func() {
			edited = ui.TextInput(c, &s.glossary[i].Source).Placeholder("原語").Label("原語").Grow(1).Basis(0).Changed() || edited
			ui.Text(c, "→").TextColor(t.TextMuted)
			edited = ui.TextInput(c, &s.glossary[i].Target).Placeholder("訳語").Label("訳語").Grow(1).Basis(0).Changed() || edited
			ui.Button(c, "−").Label("削除").OnClick(func() {
				s.glossary = slices.Delete(s.glossary, i, i+1)
				s.presetEdited()
			})
		})
	}
	rows = append(rows, func() {
		if ui.Button(c, "＋ 追加").Clicked() {
			s.glossary = append(s.glossary, plamo.Term{})
		}
	})
	group(c, t, rows...)
	if edited {
		s.presetEdited()
	}

	groupTitle(c, "文脈")
	group(c, t, func() {
		if ui.TextArea(c, &s.context).Placeholder("例：社内向けリリースノート").Lines(4, 10).Label("文脈").Grow(1).Changed() {
			s.presetEdited()
		}
	})
}
