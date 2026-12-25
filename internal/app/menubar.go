package app

import (
	"log"

	"github.com/egoist/mygo"
)

// start shows the app once it is ready: its icon in the menu bar when it
// lives there, and the main window otherwise.
func (s *session) start() {
	s.makeTray()
	if s.settings.MenuBar {
		if s.tray != nil {
			return
		}
		// Without the icon there would be no way in.
		s.setMenuBar(false)
	}
	if !mygo.App.WasOpenedAtLogin() {
		s.showMain()
	}
}

// makeTray makes the menu bar icon, hidden unless the app lives there.
// It is made at launch and never again: macOS 27 takes some 15 seconds to
// show an icon made later, and may not show one made anew at all.
func (s *session) makeTray() {
	tray, err := mygo.NewTray(mygo.TrayOptions{
		ID:             "main",
		Icon:           s.trayIcon,
		IconIsTemplate: true,
		ToolTip:        "ichigo",
		Menu:           s.trayMenu(),
	})
	if err != nil {
		log.Printf("cannot make the menu bar icon: %v", err)
		return
	}
	tray.SetVisible(s.settings.MenuBar)
	s.tray = tray
}

func (s *session) trayMenu() *mygo.Menu {
	do := func(fn func()) func(*mygo.MenuItem, *mygo.Window) {
		return func(*mygo.MenuItem, *mygo.Window) { s.act(fn)() }
	}
	return mygo.NewMenu([]*mygo.MenuItem{
		{Label: "クイック翻訳", Click: do(s.quick.toggle)},
		{Label: "クリップボードを翻訳", Click: do(s.translateClipboard)},
		mygo.Separator(),
		{Label: "ichigo を開く", Click: do(s.showMain)},
		{Label: "履歴", Click: do(s.showHistory)},
		{Label: "設定…", Click: do(func() { s.showSettings(tabGeneral) })},
		mygo.Separator(),
		{Label: "ichigo を終了", Click: do(mygo.App.Quit)},
	})
}

// setMenuBar moves the app to the menu bar, or back to the Dock.
func (s *session) setMenuBar(on bool) {
	if on && s.tray == nil {
		s.menuBarErr = "メニューバーにアイコンを表示できません"
		return
	}
	next := s.settings
	next.MenuBar = on
	stored, err := s.store.Set(next)
	if err != nil {
		s.menuBarErr = err.Error()
		return
	}
	s.settings = stored
	s.menuBarErr = ""
	if s.tray != nil {
		s.tray.SetVisible(on)
	}
	mygo.App.SetActivationPolicy(s.activationPolicy())
	// macOS deactivates an app that leaves the Dock, putting the settings
	// behind other apps' windows.
	if s.settingsWin != nil {
		s.settingsWin.Focus()
	}
}

// stayInMenuBar takes the Dock icon away that macOS gives the app as the
// user opens it again, or a URL with it.
func (s *session) stayInMenuBar() {
	if s.settings.MenuBar {
		mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	}
}

func (s *session) activationPolicy() mygo.ActivationPolicy {
	if s.settings.MenuBar {
		return mygo.ActivationPolicyAccessory
	}
	return mygo.ActivationPolicyRegular
}

func (s *session) setOpenAtLogin(on bool) {
	s.loginErr = ""
	if err := mygo.App.SetOpenAtLogin(on); err != nil {
		log.Printf("cannot change opening at login: %v", err)
		s.loginErr = "変更できません。システム設定の「ログイン項目」を確認してください"
	}
	s.openAtLogin = mygo.App.OpenAtLogin()
}
