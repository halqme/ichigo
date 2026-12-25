// Package app is the translator's user interface: its windows, menus and
// the session they show, around the page of the text and its translation.
package app

import (
	"log"
	"path/filepath"
	"runtime"

	"github.com/egoist/mygo"

	"ichigo/internal/config"
	"ichigo/internal/history"
)

// Run runs the app until it quits. trayIcon is the template image of its
// menu bar icon.
func Run(trayIcon []byte) error {
	if !mygo.App.RequestSingleInstanceLock() {
		return nil // the running instance takes over
	}
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return err
	}
	store, err := config.Load(filepath.Join(dir, "settings.json"))
	if err != nil {
		log.Printf("starting from the default settings: %v", err)
	}
	hist, err := history.Load(filepath.Join(dir, "history.json"))
	if err != nil {
		log.Printf("starting from an empty history: %v", err)
	}
	s := newSession(store, hist)
	s.trayIcon = trayIcon
	mygo.Bind(Editor{s})

	// Before Run, so that no Dock icon shows for a menu bar app.
	mygo.App.SetActivationPolicy(s.activationPolicy())
	mygo.App.SetMenu(s.menu())
	mygo.App.OnSecondInstance(func([]string, string) { s.showMain() })
	mygo.App.OnOpenFile(func(path string) {
		s.stayInMenuBar()
		s.openFile(path)
	})
	mygo.App.OnOpenURL(func(url string) {
		s.stayInMenuBar()
		s.openURL(url)
	})
	mygo.App.OnWindowAllClosed(func() {
		if runtime.GOOS != "darwin" && !s.settings.MenuBar {
			mygo.App.Quit()
		}
	})
	mygo.App.OnDidBecomeActive(s.stayInMenuBar)
	mygo.App.OnActivate(func(hasVisibleWindows bool) {
		s.stayInMenuBar()
		if !hasVisibleWindows {
			s.showMain()
		}
	})
	mygo.App.WhenReady(func() {
		s.start()
		s.registerShortcuts()
	})
	return mygo.App.Run()
}
