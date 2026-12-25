package app

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"ichigo/internal/config"
)

func click(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if err := tt.Click(name); err != nil {
		t.Fatalf("%v; texts %q", err, tt.Texts())
	}
}

func TestTheFooterFollowsTheTranslation(t *testing.T) {
	s := testSession(t)
	tt := ui.NewTester(s.view, 1080, 700)
	s.typed(1, "abc")
	tt.Frame()
	if !tt.HasText("3 文字") || tt.HasText("停止") {
		t.Errorf("before translating: %q", tt.Texts())
	}

	r := startRun(s)
	s.redraw()
	tt.Frame()
	if !tt.HasText("停止") {
		t.Errorf("translating: %q", tt.Texts())
	}
	s.main.addPiece(r, "あいう")
	s.main.finish(r, "pfnet/plamo", nil)
	tt.Frame()
	if tt.HasText("停止") || !tt.HasText(s.main.meta) {
		t.Errorf("translated: %q", tt.Texts())
	}
}

func TestChoosingALanguageShowsTheForms(t *testing.T) {
	s := testSession(t)
	tt := ui.NewTester(s.view, 1080, 700)
	click(t, tt, "翻訳先の言語")
	if err := tt.ChooseMenuItem("日本語"); err != nil {
		t.Fatal(err)
	}
	if s.settings.TargetLang != "ja" || !tt.HasText("文体") {
		t.Errorf("target %q, texts %q", s.settings.TargetLang, tt.Texts())
	}
}

func TestTheSettingsApplyAsTheyChange(t *testing.T) {
	s := testSession(t)
	s.settingsTab = tabGeneral
	tt := ui.NewTester(s.settingsView, 780, 1200)
	click(t, tt, "履歴を残す")
	if s.settings.History || s.store.Get().History {
		t.Error("the switch did not turn the history off")
	}
}

func TestTheGlossaryIsEditedInItsRows(t *testing.T) {
	s := testSession(t)
	s.settingsTab = tabPresets
	tt := ui.NewTester(s.settingsView, 780, 900)
	for range 2 {
		click(t, tt, "＋ 追加")
	}
	click(t, tt, "原語")
	tt.Type("fox")
	click(t, tt, "訳語")
	tt.Type("狐")
	if g := s.glossary; len(g) != 2 || g[0].Source != "fox" || g[0].Target != "狐" {
		t.Fatalf("glossary %+v", g)
	}
	click(t, tt, "削除")
	if g := s.glossary; len(g) != 1 || g[0].Source != "" || tt.HasText("fox") {
		t.Errorf("after deleting the first: %+v, texts %q", g, tt.Texts())
	}
}

func TestAPresetIsRenamedAsItsFieldLosesTheFocus(t *testing.T) {
	s := testSession(t)
	s.settingsTab = tabPresets
	tt := ui.NewTester(s.settingsView, 780, 900)
	click(t, tt, "プリセットの名前")
	tt.Type("技術")
	name := s.presetName
	click(t, tt, "文脈")
	if s.settings.Preset != name || name == config.DefaultPresetName {
		t.Errorf("the preset is %q, typed %q", s.settings.Preset, name)
	}
}

func TestThePanelTranslatesWhatIsTypedInIt(t *testing.T) {
	s := testSession(t)
	p := s.quick
	p.tr.input = "古い old"
	tt := ui.NewTester(p.view, quickWidth, quickHeight)
	tt.Type("new")
	if p.tr.input != "new" {
		t.Errorf("typing in the panel as it opens leaves %q", p.tr.input)
	}
	p.tr.input = "longer than before"
	s.redraw()
	ui.Flush()
	p.selectInput()
	tt.Type("again")
	if p.tr.input != "again" {
		t.Errorf("typing in the panel shown again leaves %q", p.tr.input)
	}
}

func TestTheAppStaysInTheDockWithoutAMenuBarIcon(t *testing.T) {
	s := testSession(t) // makes no icon
	s.settingsTab = tabGeneral
	tt := ui.NewTester(s.settingsView, 780, 1200)
	click(t, tt, "メニューバーに常駐")
	if s.settings.MenuBar || s.store.Get().MenuBar {
		t.Error("the app left the Dock with no icon to open it from")
	}
	if !tt.HasText("メニューバーにアイコンを表示できません") {
		t.Errorf("the settings show %q", tt.Texts())
	}
}
