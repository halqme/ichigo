package app

import (
	"slices"

	"github.com/egoist/mygo"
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

// show builds the pop-up button and reports whether the user chose a new
// value, which it stores in *value.
func (ch choice) show(c *ui.Context, value *string, label string, disabled bool) bool {
	current := slices.Index(ch.values, *value)
	shown := ""
	if current >= 0 {
		shown = ch.labels[current]
	}
	changed := false
	ui.Button(c, "").Label(label).Disabled(disabled).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, shown).MaxLines(1)
			ui.Icon(c, chevrons).Width(10).Height(10).TextColor(c.Theme().TextMuted)
		})
	}).Menu(func(m *ui.Menu) {
		for i, l := range ch.labels {
			if m.Item(l).Checked(i == current).Chosen() && i != current {
				*value, changed = ch.values[i], true
			}
		}
	})
	return changed
}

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

func (s *session) view(c *ui.Context) {
	if s.page == nil {
		return // the window draws before its web view is made
	}
	t := c.Theme()
	ui.Column(c).Fill().AlignItems(ui.Stretch).Children(func() {
		s.toolbar(c, t)
		s.serverBanner(c, t)
		ui.WebView(c, s.page).Grow(1).Margin(0, 12)
		s.footer(c, t)
	})
}

// toolbarHeight is the height of the toolbar, which is the title bar: the
// traffic lights sit at its start, centered (see showMain).
const toolbarHeight = 52

func (s *session) toolbar(c *ui.Context, t *ui.Theme) {
	bar := c.TitleBar()
	ui.Row(c).Height(max(bar.Height, toolbarHeight)).Padding(0, bar.Right+12, 0, bar.Left+12).
		Gap(6).AlignItems(ui.Center).DragWindow().Children(func() {
		next := s.settings
		if sourceChoice.show(c, &next.SourceLang, "翻訳元の言語", next.TargetLang == "auto") {
			s.changeSettings(next)
		}
		if ui.Button(c, "⇄").Label("入れ替え").Tooltip("入れ替え").Disabled(s.main.running != nil).Clicked() {
			s.swap()
		}
		if targetChoice.show(c, &next.TargetLang, "翻訳先の言語", false) {
			s.changeSettings(next)
		}
		if next.TargetLang == "ja" {
			form := string(next.Form)
			if formChoice.show(c, &form, "文体", false) {
				next.Form = config.Form(form)
				s.changeSettings(next)
			}
		}
		ui.Spacer(c)
		// A pop-up button chooses the preset; its window edits them.
		presets := choice{}
		for _, p := range s.settings.Presets {
			presets = presets.with(p.Name, p.Name)
		}
		active := s.settings.Preset
		if presets.show(c, &active, "プリセット", false) {
			s.choosePreset(active)
		}
		if ui.Button(c, "用語集…").Tooltip("⇧⌘G").Clicked() {
			s.showSettings(tabPresets)
		}
		s.statusButton(c, t)
	})
}

// serverBanner says what to do while the server does not answer, as on
// the first launch before one is set up.
func (s *session) serverBanner(c *ui.Context, t *ui.Theme) {
	if s.status.ok || s.status.checking || s.status.text == "" {
		return
	}
	ui.Row(c).Margin(0, 12, 10, 12).Padding(8, 8, 8, 14).Gap(8).Radius(10).AlignItems(ui.Center).Background(t.Surface).Children(func() {
		ui.Box(c).Width(8).Height(8).Radius(4).Background(t.Danger)
		ui.Text(c, s.status.detail).Grow(1).Shrink(1).MaxLines(1)
		if ui.Button(c, "再接続").Clicked() {
			s.checkServer()
		}
		if ui.Button(c, "設定…").Clicked() {
			s.showSettings(tabGeneral)
		}
	})
}

// statusButton tells whether the server answers; it opens the settings.
func (s *session) statusButton(c *ui.Context, t *ui.Theme) {
	status := ui.Row(c).Gap(6).Padding(4, 8).Radius(6).AlignItems(ui.Center).
		Label("サーバー").Tooltip(s.status.detail)
	if status.Hovered() {
		status.Background(t.SurfaceHover)
	}
	if status.Clicked() {
		s.showSettings(tabGeneral)
	}
	status.Children(func() {
		ui.Box(c).Width(8).Height(8).Radius(4).Background(s.statusColor(t))
		ui.Text(c, s.status.text).TextColor(t.TextMuted).MaxWidth(220).MaxLines(1)
	})
}

func (s *session) statusColor(t *ui.Theme) ui.Color {
	switch {
	case s.status.checking:
		return t.TextMuted
	case s.status.ok:
		return t.Success
	}
	return t.Danger
}

func (s *session) footer(c *ui.Context, t *ui.Theme) {
	m := s.main
	ui.Row(c).Padding(8, 12).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Textf(c, "%d 文字", len([]rune(m.input))).TextColor(t.TextMuted)
		if ui.Button(c, "クリア").Disabled(m.input == "").Clicked() {
			s.clear()
		}
		if ui.PrimaryButton(c, "翻訳").Tooltip("⌘↩").Clicked() {
			m.translate()
		}
		ui.Spacer(c)
		switch {
		case m.err != "":
			ui.Text(c, m.err).TextColor(t.Danger).MaxLines(2).Shrink(1).Tooltip(m.err)
		case m.running != nil:
			ui.Spinner(c)
			ui.Text(c, m.meta).TextColor(t.TextMuted)
		default:
			ui.Text(c, m.meta).TextColor(t.TextMuted)
			if m.cached && ui.Button(c, "訳し直す").Tooltip("⇧⌘↩").Clicked() {
				m.retranslate()
			}
		}
		view := 0
		if s.settings.Preview {
			view = 1
		}
		if ui.Segmented(c, &view, "テキスト", "プレビュー").Label("表示").Changed() {
			s.setPreview(view == 1)
		}
		if m.running != nil {
			if ui.Button(c, "停止").Tooltip("⌘.").Clicked() {
				m.stop()
			}
		}
		if ui.Button(c, "コピー").Disabled(m.running != nil || m.output == "").Clicked() {
			mygo.Clipboard.WriteText(m.output)
			c.Toast("コピーしました")
		}
	})
}
