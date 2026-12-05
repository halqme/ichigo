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

// Run runs the app until it quits.
func Run() error {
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
	mygo.Bind(Editor{s})

	mygo.App.SetMenu(s.menu())
	mygo.App.OnSecondInstance(func([]string, string) { s.showMain() })
	mygo.App.OnOpenFile(s.openFile)
	mygo.App.OnOpenURL(s.openURL)
	mygo.App.OnWindowAllClosed(func() {
		if runtime.GOOS != "darwin" {
			mygo.App.Quit()
		}
	})
	mygo.App.OnActivate(func(hasVisibleWindows bool) {
		if !hasVisibleWindows {
			s.showMain()
		}
	})
	mygo.App.WhenReady(func() {
		s.showMain()
		s.registerShortcuts()
	})
	return mygo.App.Run()
}
