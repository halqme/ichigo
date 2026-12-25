package app

import (
	"slices"

	"github.com/egoist/mygo/style"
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
	tile  style.Color
}{
	{tabGeneral, gearGlyph, style.Hex("#8e8e93")},
	{tabPresets, bookGlyph, style.Hex("#ff9500")},
}

// switchTab shows a pane; the window's title, which the Window menu
// lists, names it.
func (s *session) switchTab(tab settingsTab) {
	s.settingsTab = tab
	s.settingsWin.SetTitle(tab.title())
	s.redraw()
}

// settingsView is the settings window's, as System Settings: a sidebar of
// panes under the traffic lights, and the pane chosen in groups of rows.
func (s *session) settingsView() {
	c := ui.Current()
	bar, vibrancy := c.TitleBar(), c.Vibrancy()
	behindSidebar := func(material, plain style.Color) func() style.Color {
		return func() style.Color {
			if vibrancy.Get() {
				return material
			}
			return plain
		}
	}
	c.Root().Style(style.Background(behindSidebar(style.Transparent, style.Palette.Background)))
	ui.Row().Style(fill, style.Align(style.Stretch)).Children(func() {
		ui.Column().Style(style.Width(220), style.Gap(2), style.Align(style.Stretch),
			style.Background(behindSidebar(style.Transparent, style.Palette.Surface)),
			style.Dynamic(func() style.Attr { return style.Padding(max(bar.Get().Bottom, 28)+14, 10, 10, 10) }),
		).DragWindow().Children(func() {
			s.serverItem()
			ui.Box().Style(style.Height(10))
			for _, p := range panes {
				s.sidebarItem(p.tab, p.glyph, p.tile)
			}
		})
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Stretch), style.Background(style.Palette.Background)).Children(func() {
			ui.Row().Style(style.Padding(0, 24), style.Align(style.Center),
				style.Dynamic(func() style.Attr { return style.Height(max(bar.Get().Height, 52)) }),
			).DragWindow().Children(func() {
				ui.Text(follow(s, func() string { return s.settingsTab.title() })).Style(style.FontSize(17), style.FontWeight(style.Bold))
			})
			ui.DynamicOn(follow(s, func() settingsTab { return s.settingsTab }), func(tab settingsTab) {
				ui.ScrollView().Style(style.Grow(1)).Children(func() {
					ui.Column().Style(style.Padding(4, 24, 24, 24), style.Gap(8), style.Align(style.Stretch)).Children(func() {
						switch tab {
						case tabPresets:
							s.presetsPane()
						default:
							s.generalPane()
						}
					})
				})
			})
		})
	})
}

// tile is an icon as System Settings shows a pane's: a white glyph on a
// colored rounded square.
func tile[V style.ColorValue](glyph *ui.SVG, color V, size float32) {
	ui.Box().Style(style.Width(size), style.Height(size), style.Radius(size*0.23), style.Background(color), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
		ui.Icon(glyph).Style(style.Width(size*0.62), style.Height(size*0.62), style.TextColor(style.Hex("#ffffff")))
	})
}

// serverItem tops the sidebar with the server's state, as an account
// does in System Settings; it shows the general pane, where the server is.
func (s *session) serverItem() {
	ui.Row().Style(style.Padding(6, 8), style.Gap(10), style.Radius(8), style.Align(style.Center),
		style.Hover(style.Background(style.Palette.SurfaceHover))).
		Label("サーバー").OnClick(func() { s.switchTab(tabGeneral) }).
		Children(func() {
			tile(serverGlyph, follow(s, s.statusColor), 36)
			ui.Column().Style(style.Gap(1), style.MinWidth(0)).Children(func() {
				ui.Text("モデル").Style(style.FontSize(14))
				ui.Text(follow(s, func() string { return s.status.text })).Style(style.FontSize(12), muted, style.MaxLines(1))
			})
		})
}

func (s *session) sidebarItem(tab settingsTab, glyph *ui.SVG, color style.Color) {
	ui.Row().Style(style.Padding(5, 8), style.Gap(10), style.Radius(8), style.Align(style.Center),
		style.Dynamic(follow(s, func() style.Attr {
			if s.settingsTab == tab {
				return style.Background(style.Palette.SurfacePressed)
			}
			return style.Hover(style.Background(style.Palette.SurfaceHover))
		}))).
		Label(tab.title()).OnClick(func() { s.switchTab(tab) }).
		Children(func() {
			tile(glyph, color, 22)
			ui.Text(tab.title()).Style(style.FontSize(14))
		})
}

// groupTitle heads a group, above it.
func groupTitle(title string) {
	ui.Text(title).Style(style.FontWeight(style.Bold), style.Padding(16, 4, 2, 4))
}

// group is a rounded box of rows parted by lines, as System Settings'.
func group(rows ...func()) {
	groupBox(func() {
		for i, row := range rows {
			if i > 0 {
				ui.Divider()
			}
			groupRow(row)
		}
	})
}

func groupBox(rows func()) {
	ui.Column().Style(style.Padding(0, 14), style.Radius(10), style.Background(style.Palette.Surface), style.Align(style.Stretch)).Children(rows)
}

func groupRow(row func()) {
	ui.Row().Style(style.Padding(10, 0), style.Gap(12), style.Align(style.Center), style.MinHeight(44)).Children(row)
}

// label is the start of a row: its title.
func label(title string) {
	ui.Text(title).Style(style.Grow(1), style.MinWidth(0))
}

// labelErr is the start of a row whose setting may have failed to apply:
// its title, and what went wrong under it.
func (s *session) labelErr(title string, err func() string) {
	ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
		ui.Text(title)
		ui.Show(follow(s, func() bool { return err() != "" }), func() {
			ui.Text(follow(s, err)).Style(style.FontSize(12), style.TextColor(style.Palette.Danger))
		})
	})
}

// toggle ends a row with a switch of the state get reads.
func (s *session) toggle(title string, get func() bool, set func(bool)) {
	on, changed := edit(s, get, set)
	ui.Switch(on, "").Label(title).OnChange(changed)
}

// generalPane holds the server and how to translate. Changes apply as
// they are made; the server URL once submitted, so a half-typed one is
// not tried.
func (s *session) generalPane() {
	connect := s.act(func() { s.useServer(s.withServerURL()) })
	groupTitle("サーバー")
	group(func() {
		ui.Text("URL").Style(style.Width(60))
		url, typed := edit(s, func() string { return s.serverURL }, func(url string) { s.serverURL = url })
		ui.TextInput(url).Placeholder("http://127.0.0.1:8080").OnSubmit(connect).
			OnChange(typed).Label("サーバー URL").Style(style.Grow(1))
		ui.Button("接続").Disabled(follow(s, func() bool { return s.status.checking })).OnClick(connect)
	}, func() {
		dot(follow(s, s.statusColor))
		ui.Text(follow(s, func() string {
			if s.status.checking {
				return "確認中…"
			}
			return s.status.detail
		})).Style(muted, style.Shrink(1))
	}, func() {
		label("モデル")
		s.popUp("モデル", s.models, func() string { return s.settings.Model }, func(model string) {
			next := s.settings
			next.Model = model
			s.useServer(next)
		})
	})

	groupTitle("翻訳")
	group(func() {
		label("自動翻訳")
		s.toggle("自動翻訳", func() bool { return s.settings.AutoTranslate }, func(on bool) {
			next := s.settings
			next.AutoTranslate = on
			s.save(next)
		})
	}, func() {
		label("履歴を残す")
		s.toggle("履歴を残す", func() bool { return s.settings.History }, func(on bool) {
			next := s.settings
			next.History = on
			s.save(next)
		})
	}, func() {
		label("選択中のテキストを翻訳する場所")
		s.popUp("選択中のテキストを翻訳する場所", always(outputChoice), func() string { return string(s.settings.SelectionOutput) }, func(out string) {
			next := s.settings
			next.SelectionOutput = config.Output(out)
			s.save(next)
		})
	})

	groupTitle("起動")
	group(func() {
		s.labelErr("メニューバーに常駐", func() string { return s.menuBarErr })
		s.toggle("メニューバーに常駐", func() bool { return s.settings.MenuBar }, s.setMenuBar)
	}, func() {
		s.labelErr("ログイン時に開く", func() string { return s.loginErr })
		s.toggle("ログイン時に開く", func() bool { return s.openAtLogin }, s.setOpenAtLogin)
	})

	groupTitle("ショートカット")
	var rows []func()
	for _, a := range shortcutActions() {
		rows = append(rows, func() { s.shortcutRow(a) })
	}
	group(rows...)
}

// models are the models of the server, and the one set when the server
// does not have it.
func (s *session) models() choice {
	ch := choice{}.with("", autoModel)
	for _, id := range s.status.models {
		ch = ch.with(id, id)
	}
	if m := s.settings.Model; m != "" && !slices.Contains(s.status.models, m) {
		ch = ch.with(m, m)
	}
	return ch
}

func (s *session) shortcutRow(a shortcutAction) {
	s.labelErr(a.title, func() string { return s.shortcutErrs[a.id] })

	recording := func() bool { return s.recording == a.id }
	// stop ends recording as the user turns to something else.
	stop := func() {
		if recording() {
			s.stopRecording()
			s.redraw()
		}
	}
	var field ui.Element
	field = ui.Box().Focusable().Role(ui.RoleButton).Label(a.title+"のショートカット").
		Style(style.MinWidth(110), style.Padding(4, 10), style.Radius(6), style.Background(style.Palette.Background),
			style.Align(style.Center), style.Justify(style.Center),
			style.Dynamic(follow(s, func() style.Attr {
				if recording() {
					return style.Of(style.BorderWidth(2), style.BorderColor(style.Palette.Accent))
				}
				return style.Of(style.BorderWidth(1), style.BorderColor(style.Palette.Border))
			}))).
		OnKey(func(ev ui.KeyEvent) bool {
			if !recording() || ev.Key == ui.KeyUnknown {
				return false
			}
			s.recordKey(a, ev.Mods, ev.Key)
			s.redraw()
			return true
		}).
		OnFocus(func(focused bool) {
			if !focused {
				stop()
			}
		}).
		OnClick(func() {
			if recording() {
				stop()
				return
			}
			field.Focus()
			s.startRecording(a)
			s.redraw()
		}).
		Children(func() {
			ui.Text(follow(s, func() string {
				switch acc := s.settings.Shortcuts[a.id]; {
				case recording():
					return "キーを入力"
				case acc == "":
					return "なし"
				default:
					return shortcutText(acc)
				}
			})).Style(style.TextColor(follow(s, func() style.Color {
				if recording() || s.settings.Shortcuts[a.id] == "" {
					return style.Palette.TextMuted
				}
				return style.Palette.Text
			})))
		})
	ui.Watch(ui.Current().WindowActive().Get, func(active, _ bool) {
		if !active {
			stop()
		}
	})
	ui.OnCleanup(func() {
		if recording() {
			s.stopRecording()
		}
	})
	ui.Button("×").Label("ショートカットを削除").
		Disabled(follow(s, func() bool { return s.settings.Shortcuts[a.id] == "" || recording() })).
		OnClick(s.act(func() { s.setShortcut(a, "") }))
}

// withServerURL is the settings with the server URL typed.
func (s *session) withServerURL() config.Settings {
	next := s.settings
	next.ServerURL = s.serverURL
	return next
}
