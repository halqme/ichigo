package app

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// showMain opens the main window, or brings it to the front. Its toolbar
// is its title bar; only the text and its translation are a web page.
func (s *session) showMain() {
	if s.win != nil {
		s.win.Restore()
		s.win.Focus()
		return
	}
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:                "ichigo",
		Width:                1080,
		Height:               700,
		MinWidth:             720,
		MinHeight:            440,
		StateKey:             "main",
		Content:              ui.View(s.view),
		TitleBarStyle:        mygo.TitleBarHidden,
		TrafficLightPosition: &mygo.Point{X: 18, Y: (toolbarHeight - 14) / 2},
	})
	page, err := win.NewWebView(mygo.WebViewOptions{URL: "/", Transparent: true})
	if err != nil {
		log.Fatal(err)
	}
	s.win, s.page = win, page
	win.OnClosed(func() { s.win, s.page = nil, nil })
	s.checkServer()
	s.redraw()
}

// showSettings opens the settings window on a pane: a window of its own,
// as System Settings, whose changes apply at once.
func (s *session) showSettings(tab settingsTab) {
	if s.settingsWin == nil {
		s.serverURL = s.settings.ServerURL
		s.openAtLogin, s.loginErr, s.menuBarErr = mygo.App.OpenAtLogin(), "", ""
		s.settingsWin = mygo.NewWindow(mygo.WindowOptions{
			Title:                tab.title(),
			Width:                780,
			Height:               560,
			MinWidth:             680,
			MinHeight:            420,
			DisableFullScreen:    true,
			TitleBarStyle:        mygo.TitleBarHidden,
			TrafficLightPosition: &mygo.Point{X: 20, Y: 20},
			Vibrancy:             mygo.VibrancySidebar,
			StateKey:             "settings",
			Content:              ui.View(s.settingsView),
		})
		s.settingsWin.OnClosed(func() { s.settingsWin = nil })
		s.checkServer()
	}
	s.switchTab(tab)
	s.settingsWin.Focus()
}

// menu is the menu bar: the app's commands, with their shortcuts.
func (s *session) menu() *mygo.Menu {
	do := func(fn func()) func(*mygo.MenuItem, *mygo.Window) {
		return func(*mygo.MenuItem, *mygo.Window) {
			fn()
			s.redraw()
		}
	}
	inMain := func(fn func()) func(*mygo.MenuItem, *mygo.Window) {
		return do(func() {
			if s.win != nil {
				fn()
			}
		})
	}
	return mygo.NewMenu([]*mygo.MenuItem{
		{Label: "ichigo", Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleAbout},
			mygo.Separator(),
			{Label: "設定…", Accelerator: "CmdOrCtrl+,", Click: do(func() { s.showSettings(tabGeneral) })},
			mygo.Separator(),
			{Role: mygo.RoleHide},
			{Role: mygo.RoleHideOthers},
			{Role: mygo.RoleUnhide},
			mygo.Separator(),
			{Role: mygo.RoleQuit},
		}},
		{Role: mygo.RoleEditMenu},
		{Label: "翻訳", Submenu: []*mygo.MenuItem{
			{Label: "翻訳", Accelerator: "CmdOrCtrl+Enter", Click: inMain(s.main.translate)},
			{Label: "訳し直す", Accelerator: "CmdOrCtrl+Shift+Enter", Click: inMain(s.main.retranslate)},
			{Label: "停止", Accelerator: "CmdOrCtrl+.", Click: inMain(s.main.stop)},
			mygo.Separator(),
			{Label: "入れ替え", Click: inMain(s.swap)},
			{Label: "クリア", Click: inMain(s.clear)},
			mygo.Separator(),
			{Label: "履歴", Accelerator: "CmdOrCtrl+Y", Click: do(s.showHistory)},
			{Label: "用語集…", Accelerator: "CmdOrCtrl+Shift+G", Click: do(func() { s.showSettings(tabPresets) })},
		}},
		{Role: mygo.RoleViewMenu},
		{Role: mygo.RoleWindowMenu},
	})
}
