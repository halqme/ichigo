package app

import (
	"log"
	"time"

	"ichigo/internal/history"
	"ichigo/internal/translation"
)

// record keeps the translation of req, finished by model, in the history,
// unless the settings turn it off. Its text came from from.
func (s *session) record(req translation.Request, text, model string, from history.Origin) {
	if !s.settings.History {
		return
	}
	err := s.history.Add(history.Entry{
		Time: time.Now(), Origin: from, Request: req, Preset: s.settings.Preset,
		Translation: text, Model: model,
	})
	if err != nil {
		log.Print(err)
	}
}
