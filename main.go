// Ichigo translates with a PlaMo Translate model that a local llama.cpp
// server runs.
package main

import (
	"log"

	"ichigo/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
