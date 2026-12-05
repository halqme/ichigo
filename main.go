package main

import (
	"log"
	"path/filepath"
	"runtime"

	"github.com/egoist/mygo"
)

func main() {
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		log.Fatal(err)
	}
	path := filepath.Join(dir, "settings.json")
	store, err := LoadSettings(path)
	if err != nil {
		log.Printf("starting from the default settings: %v", err)
		store = &SettingsStore{path: path, cur: defaultSettings()}
	}
	s := newSession(store)
	mygo.Bind(Editor{s})

	mygo.App.SetMenu(s.menu())
	mygo.App.OnSecondInstance(func([]string, string) { s.showMain() })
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
	mygo.App.WhenReady(s.showMain)
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
