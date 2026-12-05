package app

import (
	"slices"

	"github.com/egoist/mygo/ui"

	"ichigo/internal/config"
)

// settingsTab is a pane of the settings window.
type settingsTab string

const (
	tabGeneral settingsTab = "general"
	tabPresets settingsTab = "presets"
)

func (tab settingsTab) title() string {
	if tab == tabPresets {
		return "用語集"
	}
	return "一般"
}

func mustSVG(src string) *ui.SVG {
	svg, err := ui.ParseSVG([]byte(src))
	if err != nil {
		panic(err)
	}
	return svg
}

// Glyphs of the sidebar's icons, white on a colored tile as System
// config.Settings draws them.
var (
	gearGlyph   = mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.8-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1.1-1.5 1.7 1.7 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.8 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.5-1.1 1.7 1.7 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.8.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.8V9a1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z"/></svg>`)
	bookGlyph   = mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M2 4.5h6a4 4 0 0 1 4 4V21a3 3 0 0 0-3-3H2z"/><path d="M22 4.5h-6a4 4 0 0 0-4 4V21a3 3 0 0 1 3-3h7z"/></svg>`)
	serverGlyph = mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="7" rx="2"/><rect x="3" y="13" width="18" height="7" rx="2"/><path d="M7 7.5h.01M7 16.5h.01"/></svg>`)
)

var outputChoice = choice{}.
	with(string(config.OutputQuick), "クイック翻訳").
	with(string(config.OutputMain), "メインウィンドウ")

var panes = []struct {
	tab   settingsTab
	glyph *ui.SVG
	tile  ui.Color
}{
	{tabGeneral, gearGlyph, ui.Hex("#8e8e93")},
	{tabPresets, bookGlyph, ui.Hex("#ff9500")},
}

// switchTab shows a pane; the window's title, which the Window menu
// lists, names it.
func (s *session) switchTab(tab settingsTab) {
	s.settingsTab = tab
	s.settingsWin.SetTitle(tab.title())
	s.settingsWin.Invalidate()
}

// settingsView is the settings window's, as System Settings: a sidebar of
// panes under the traffic lights, and the pane chosen in groups of rows.
func (s *session) settingsView(c *ui.Context) {
	t := c.Theme()
	if c.Vibrancy() {
		c.Root().Background(ui.Transparent)
	}
	bar := c.TitleBar()
	ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
		sidebar := ui.Column(c).Width(220).Padding(max(bar.Bottom, 28)+14, 10, 10, 10).Gap(2).AlignItems(ui.Stretch).DragWindow()
		if !c.Vibrancy() {
			sidebar.Background(t.Surface)
		}
		sidebar.Children(func() {
			s.serverItem(c, t)
			ui.Box(c).Height(10)
			for _, p := range panes {
				s.sidebarItem(c, t, p.tab, p.glyph, p.tile)
			}
		})
		ui.Column(c).Grow(1).MinWidth(0).AlignItems(ui.Stretch).Background(t.Background).Children(func() {
			ui.Row(c).Height(max(bar.Height, 52)).Padding(0, 24).AlignItems(ui.Center).DragWindow().Children(func() {
				ui.Text(c, s.settingsTab.title()).FontSize(17).Bold()
			})
			ui.Scroll(c).Grow(1).Children(func() {
				ui.Column(c).Padding(4, 24, 24, 24).Gap(8).AlignItems(ui.Stretch).Children(func() {
					switch s.settingsTab {
					case tabPresets:
						s.presetsPane(c, t)
					default:
						s.generalPane(c, t)
					}
				})
			})
		})
	})
}

// tile is an icon as System Settings shows a pane's: a white glyph on a
// colored rounded square.
func tile(c *ui.Context, glyph *ui.SVG, color ui.Color, size float32) {
	ui.Box(c).Width(size).Height(size).Radius(size * 0.23).Background(color).Center().Children(func() {
		ui.Icon(c, glyph).Width(size * 0.62).Height(size * 0.62).TextColor(ui.Hex("#ffffff"))
	})
}

// serverItem tops the sidebar with the server's state, as an account
// does in System Settings; it shows the general pane, where the server is.
func (s *session) serverItem(c *ui.Context, t *ui.Theme) {
	item := ui.Row(c).Padding(6, 8).Gap(10).Radius(8).AlignItems(ui.Center).Label("サーバー")
	if item.Hovered() {
		item.Background(t.SurfaceHover)
	}
	if item.Clicked() {
		s.switchTab(tabGeneral)
	}
	item.Children(func() {
		color := s.statusColor(t)
		tile(c, serverGlyph, color, 36)
		ui.Column(c).Gap(1).MinWidth(0).Children(func() {
			ui.Text(c, "モデル").FontSize(14)
			ui.Text(c, s.status.text).FontSize(12).TextColor(t.TextMuted).MaxLines(1)
		})
	})
}

func (s *session) sidebarItem(c *ui.Context, t *ui.Theme, tab settingsTab, glyph *ui.SVG, color ui.Color) {
	item := ui.Row(c.Key(string(tab))).Padding(5, 8).Gap(10).Radius(8).AlignItems(ui.Center).Label(tab.title())
	switch {
	case s.settingsTab == tab:
		item.Background(t.SurfacePressed)
	case item.Hovered():
		item.Background(t.SurfaceHover)
	}
	if item.Clicked() {
		s.switchTab(tab)
	}
	item.Children(func() {
		tile(c, glyph, color, 22)
		ui.Text(c, tab.title()).FontSize(14)
	})
}

// groupTitle heads a group, above it.
func groupTitle(c *ui.Context, title string) {
	ui.Text(c, title).Bold().Padding(16, 4, 2, 4)
}

// group is a rounded box of rows parted by lines, as System Settings'.
func group(c *ui.Context, t *ui.Theme, rows ...func()) {
	ui.Column(c).Padding(0, 14).Radius(10).Background(t.Surface).AlignItems(ui.Stretch).Children(func() {
		for i, row := range rows {
			if i > 0 {
				ui.Divider(c)
			}
			ui.Row(c.Key(i)).Padding(10, 0).Gap(12).AlignItems(ui.Center).MinHeight(44).Children(row)
		}
	})
}

// label is the start of a row: its title, and a note under it.
func label(c *ui.Context, t *ui.Theme, title, note string) {
	ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
		ui.Text(c, title)
		if note != "" {
			ui.Text(c, note).FontSize(12).TextColor(t.TextMuted).Wrap()
		}
	})
}

// generalPane holds the server and how to translate. Changes apply as
// they are made; the server URL once submitted, so a half-typed one is
// not tried.
func (s *session) generalPane(c *ui.Context, t *ui.Theme) {
	groupTitle(c, "サーバー")
	group(c, t, func() {
		ui.Text(c, "URL").Width(60)
		if ui.TextInput(c, &s.serverURL).Placeholder("http://127.0.0.1:8080").Label("サーバー URL").Grow(1).Submitted() {
			s.useServer(s.withServerURL())
		}
		if ui.Button(c, "接続").Disabled(s.status.checking).Clicked() {
			s.useServer(s.withServerURL())
		}
	}, func() {
		detail := s.status.detail
		if s.status.checking {
			detail = "確認中…"
		}
		ui.Box(c).Width(8).Height(8).Radius(4).Background(s.statusColor(t))
		ui.Text(c, detail).TextColor(t.TextMuted).Wrap().Shrink(1)
	}, func() {
		label(c, t, "モデル", "")
		next := s.settings
		models := choice{}.with("", autoModel)
		for _, id := range s.status.models {
			models = models.with(id, id)
		}
		if next.Model != "" && !slices.Contains(s.status.models, next.Model) {
			models = models.with(next.Model, next.Model)
		}
		if models.show(c, &next.Model, "モデル", false) {
			s.useServer(next)
		}
	})

	groupTitle(c, "翻訳")
	group(c, t, func() {
		label(c, t, "自動翻訳", "")
		next := s.settings
		if ui.Switch(c, &next.AutoTranslate).Label("自動翻訳").Changed() {
			s.save(next)
		}
	}, func() {
		label(c, t, "履歴を残す", "")
		next := s.settings
		if ui.Switch(c, &next.History).Label("履歴を残す").Changed() {
			s.save(next)
		}
	}, func() {
		label(c, t, "選択中のテキストを翻訳する場所", "")
		next := s.settings
		out := string(next.SelectionOutput)
		if outputChoice.show(c, &out, "選択中のテキストを翻訳する場所", false) {
			next.SelectionOutput = config.Output(out)
			s.save(next)
		}
	})

	groupTitle(c, "ショートカット")
	var rows []func()
	for _, a := range shortcutActions() {
		rows = append(rows, func() { s.shortcutRow(c, t, a) })
	}
	group(c, t, rows...)
}

func (s *session) shortcutRow(c *ui.Context, t *ui.Theme, a shortcutAction) {
	ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
		ui.Text(c, a.title)
		if note := s.shortcutErrs[a.id]; note != "" {
			ui.Text(c, note).FontSize(12).TextColor(t.Danger).Wrap()
		}
	})

	acc := s.settings.Shortcuts[a.id]
	field := ui.Box(c.Key(a.id)).Focusable().Role(ui.RoleButton).Label(a.title+"のショートカット").
		MinWidth(110).Padding(4, 10).Radius(6).Background(t.Background).Border(1, t.Border).Center()
	field.HandleInput(func(ev ui.InputEvent) bool {
		if s.recording != a.id || ev.Kind != ui.InputKeyDown || ev.Key == ui.KeyUnknown {
			return false
		}
		s.recordKey(a, ev.Mods, ev.Key)
		s.redraw()
		return true
	})
	field.OnUnmount(func() {
		if s.recording == a.id {
			s.stopRecording()
		}
	})
	if field.Clicked() {
		if s.recording == a.id {
			s.stopRecording()
		} else {
			s.startRecording(a)
		}
	}
	if s.recording == a.id {
		focused := field.Focused()
		switch {
		case !c.WindowActive() || s.recordingFocused && !focused:
			s.stopRecording()
		case !focused:
			field.Focus()
		default:
			s.recordingFocused = true
		}
	}

	text, color := shortcutText(acc), t.Text
	switch {
	case s.recording == a.id:
		text, color = "キーを入力", t.TextMuted
		field.Border(2, t.Accent)
	case acc == "":
		text, color = "なし", t.TextMuted
	}
	field.Children(func() {
		ui.Text(c, text).TextColor(color)
	})
	ui.Button(c, "×").Label("ショートカットを削除").Disabled(acc == "" || s.recording == a.id).OnClick(func() {
		s.setShortcut(a, "")
	})
}

// withServerURL is the settings with the server URL typed.
func (s *session) withServerURL() config.Settings {
	next := s.settings
	next.ServerURL = s.serverURL
	return next
}
