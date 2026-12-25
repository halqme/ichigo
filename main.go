// Ichigo translates with a PlaMo Translate model that a local llama.cpp
// server runs.
package main

import (
	_ "embed"
	"log"

	"ichigo/internal/app"
)

//go:embed resources/tray.png
var trayIcon []byte

func main() {
	if err := app.Run(trayIcon); err != nil {
		log.Fatal(err)
	}
}
