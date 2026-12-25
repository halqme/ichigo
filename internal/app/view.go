package app

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"ichigo/internal/config"
)

// language is a code the PlaMo Translate chat template accepts.
type language struct{ code, name string }

var languages = []language{
	{"ja", "日本語"},
	{"ja-easy", "やさしい日本語"},
	{"en", "英語"},
	{"zh-hans", "中国語（簡体字）"},
	{"zh-hant", "中国語（繁体字）"},
	{"ko", "韓国語"},
	{"fr", "フランス語"},
	{"de", "ドイツ語"},
	{"es", "スペイン語"},
	{"it", "イタリア語"},
	{"pt", "ポルトガル語"},
	{"ru", "ロシア語"},
	{"vi", "ベトナム語"},
	{"th", "タイ語"},
	{"id", "インドネシア語"},
}

// choice is a pop-up button of labeled values. It opens the system's
// menu, with a check on the value chosen, as macOS pop-up buttons do;
// ui.Select would draw its options in the window instead.
type choice struct {
	values, labels []string
}

func (ch choice) with(value, label string) choice {
	return choice{append(ch.values, value), append(ch.labels, label)}
}

// chevrons is the up and down arrows of a pop-up button.
var chevrons = mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="m7 9 5-5 5 5M7 15l5 5 5-5"/></svg>`)

// popUp is a pop-up button of the choices options returns, showing the
// value current returns; chosen runs as the user chooses another.
func (s *session) popUp(label string, options func() choice, current func() string, chosen func(string)) ui.Element {
	shown := follow(s, func() string {
		ch := options()
		if i := slices.Index(ch.values, current()); i >= 0 {
			return ch.labels[i]
		}
		return ""
	})
	return ui.Button("").Label(label).Children(func() {
		ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
			ui.Text(shown).Style(style.MaxLines(1))
			ui.Icon(chevrons).Style(style.Width(10), style.Height(10), style.TextColor(style.Palette.TextMuted))
		})
	}).Menu(func(m *ui.Menu) {
		ch, now := options(), current()
		for i, l := range ch.labels {
			m.Item(l).Checked(ch.values[i] == now).OnClick(s.act(func() {
				if ch.values[i] != now {
					chosen(ch.values[i])
				}
			}))
		}
	})
}

// always is the options of a pop-up button whose choices stay the same.
func always(ch choice) func() choice { return func() choice { return ch } }

func languageChoice(first, firstLabel string, easy bool) choice {
	ch := choice{}.with(first, firstLabel)
	for _, l := range languages {
		if l.code != "ja-easy" || easy {
			ch = ch.with(l.code, l.name)
		}
	}
	return ch
}

var (
	sourceChoice = languageChoice("", "自動検出", false)
	targetChoice = languageChoice("auto", "自動（日⇄英）", true)
	formChoice   = choice{}.with("", "文体").with("polite", "です・ます").with("plain", "だ・である")
	autoModel    = "自動"
)

func (s *session) view() {
	ui.Column().Style(fill, style.Align(style.Stretch)).Children(func() {
		s.toolbar()
		s.serverBanner()
		// The view runs before showMain has made the page.
		ui.Show(follow(s, func() bool { return s.page != nil }), func() {
			ui.WebView(s.page).Style(style.Grow(1), style.Margin(0, 12))
		})
		s.footer()
	})
}

var (
	fill  = style.Of(style.Width(style.Fill), style.Height(style.Fill))
	muted = style.TextColor(style.Palette.TextMuted)
)

// toolbarHeight is the height of the toolbar, which is the title bar: the
// traffic lights sit at its start, centered (see showMain).
const toolbarHeight = 52

// inTitleBar styles a row in the place of the title bar, which leaves
// room for the window's controls.
func inTitleBar() style.Attr {
	bar := ui.Current().TitleBar()
	return style.Dynamic(func() style.Attr {
		b := bar.Get()
		return style.Of(style.Height(max(b.Height, toolbarHeight)), style.Padding(0, b.Right+12, 0, b.Left+12))
	})
}

func (s *session) toolbar() {
	ui.Row().Style(inTitleBar(), style.Gap(6), style.Align(style.Center)).DragWindow().Children(func() {
		s.popUp("翻訳元の言語", always(sourceChoice), func() string { return s.settings.SourceLang }, func(lang string) {
			next := s.settings
			next.SourceLang = lang
			s.changeSettings(next)
		}).Disabled(follow(s, func() bool { return s.settings.TargetLang == "auto" }))
		ui.Button("⇄").Label("入れ替え").Tooltip("入れ替え").
			Disabled(follow(s, func() bool { return s.main.running != nil })).OnClick(s.act(s.swap))
		s.popUp("翻訳先の言語", always(targetChoice), func() string { return s.settings.TargetLang }, func(lang string) {
			next := s.settings
			next.TargetLang = lang
			s.changeSettings(next)
		})
		ui.Show(follow(s, func() bool { return s.settings.TargetLang == "ja" }), func() {
			s.popUp("文体", always(formChoice), func() string { return string(s.settings.Form) }, func(form string) {
				next := s.settings
				next.Form = config.Form(form)
				s.changeSettings(next)
			})
		})
		ui.Spacer()
		// A pop-up button chooses the preset; its window edits them.
		s.presetPopUp()
		ui.Button("用語集…").Tooltip("⇧⌘G").OnClick(func() { s.showSettings(tabPresets) })
		s.statusButton()
	})
}

func (s *session) presetPopUp() {
	s.popUp("プリセット", func() choice {
		ch := choice{}
		for _, p := range s.settings.Presets {
			ch = ch.with(p.Name, p.Name)
		}
		return ch
	}, func() string { return s.settings.Preset }, s.choosePreset)
}

// serverBanner says what to do while the server does not answer, as on
// the first launch before one is set up.
func (s *session) serverBanner() {
	ui.Show(follow(s, func() bool { return !s.status.ok && !s.status.checking && s.status.text != "" }), func() {
		ui.Row().Style(style.Margin(0, 12, 10, 12), style.Padding(8, 8, 8, 14), style.Gap(8), style.Radius(10),
			style.Align(style.Center), style.Background(style.Palette.Surface)).Children(func() {
			dot(style.Palette.Danger)
			ui.Text(follow(s, func() string { return s.status.detail })).Style(style.Grow(1), style.Shrink(1), style.MaxLines(1))
			ui.Button("再接続").OnClick(s.act(s.checkServer))
			ui.Button("設定…").OnClick(func() { s.showSettings(tabGeneral) })
		})
	})
}

// dot is a small round light.
func dot[V style.ColorValue](color V) {
	ui.Box().Style(style.Width(8), style.Height(8), style.Radius(4), style.Background(color))
}

// statusButton tells whether the server answers; it opens the settings.
func (s *session) statusButton() {
	ui.Row().Style(style.Gap(6), style.Padding(4, 8), style.Radius(6), style.Align(style.Center),
		style.Hover(style.Background(style.Palette.SurfaceHover))).
		Label("サーバー").Tooltip(follow(s, func() string { return s.status.detail })).
		OnClick(func() { s.showSettings(tabGeneral) }).
		Children(func() {
			dot(follow(s, s.statusColor))
			ui.Text(follow(s, func() string { return s.status.text })).Style(muted, style.MaxWidth(220), style.MaxLines(1))
		})
}

func (s *session) statusColor() style.Color {
	switch {
	case s.status.checking:
		return style.Palette.TextMuted
	case s.status.ok:
		return style.Palette.Success
	}
	return style.Palette.Danger
}

func (s *session) footer() {
	c := ui.Current()
	m := s.main
	ui.Row().Style(style.Padding(8, 12), style.Gap(8), style.Align(style.Center)).Children(func() {
		ui.Text(follow(s, func() string { return fmt.Sprintf("%d 文字", len([]rune(m.input))) })).Style(muted)
		ui.Button("クリア").Disabled(follow(s, func() bool { return m.input == "" })).OnClick(s.act(s.clear))
		ui.PrimaryButton("翻訳").Tooltip("⌘↩").OnClick(s.act(m.translate))
		ui.Spacer()
		s.progress(m, 2)
		preview, changed := edit(s, func() int {
			if s.settings.Preview {
				return 1
			}
			return 0
		}, func(view int) { s.setPreview(view == 1) })
		ui.Segmented(preview, "テキスト", "プレビュー").Label("表示").OnChange(changed)
		ui.Show(follow(s, func() bool { return m.running != nil }), func() {
			ui.Button("停止").Tooltip("⌘.").OnClick(s.act(m.stop))
		})
		copyButton(s, c, ui.Button("コピー"), m)
	})
}

// progress tells how the translation of tr goes: what failed, in errLines
// lines at most, that it runs, or how it was made.
func (s *session) progress(tr *translator, errLines int) {
	const (
		failed = iota
		running
		done
	)
	meta := follow(s, func() string { return tr.meta })
	ui.DynamicOn(follow(s, func() int {
		switch {
		case tr.err != "":
			return failed
		case tr.running != nil:
			return running
		}
		return done
	}), func(state int) {
		switch state {
		case failed:
			err := follow(s, func() string { return tr.err })
			ui.Text(err).Style(style.TextColor(style.Palette.Danger), style.MaxLines(errLines), style.Shrink(1)).Tooltip(err)
		case running:
			ui.Spinner()
			ui.Text(meta).Style(muted)
		default:
			ui.Text(meta).Style(muted, style.MaxLines(1), style.Shrink(1))
			ui.Show(follow(s, func() bool { return tr.cached }), func() {
				ui.Button("訳し直す").Tooltip("⇧⌘↩").OnClick(s.act(tr.retranslate))
			})
		}
	})
}

// copyButton makes button copy the translation of tr once it is done.
func copyButton(s *session, c *ui.Context, button ui.Element, tr *translator) {
	button.Disabled(follow(s, func() bool { return tr.running != nil || tr.output == "" })).OnClick(func() {
		mygo.Clipboard.WriteText(tr.output)
		c.Toast("コピーしました")
	})
}
