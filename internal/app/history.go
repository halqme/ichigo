package app

import (
	"log"
	"slices"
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
	s.historyWin.stale = true
}

// cacheHistory puts the latest translations of the history in the cache,
// to show them again without a request after a restart.
func (s *session) cacheHistory() {
	entries := s.history.Entries()
	for _, e := range slices.Backward(entries[:min(len(entries), cacheSize)]) {
		s.cache.Add(e.Request.Key(), translation.Entry{Text: e.Translation, Model: e.Model})
	}
}

// openEntry shows the text and translation of e in the main window,
// without translating it again: the settings stay as they are, and
// translating again uses them.
func (s *session) openEntry(e history.Entry) {
	s.showMain()
	m := s.main
	m.stopTimer()
	if m.running != nil {
		m.running.cancel()
		m.running = nil
	}
	s.replaceInput(e.Request.Text)
	m.from = e.Origin
	s.cache.Add(e.Request.Key(), translation.Entry{Text: e.Translation, Model: e.Model})
	m.output, m.stale, m.cached, m.err = e.Translation, false, true, ""
	m.meta = shortModel(e.Model) + " · 履歴"
	m.changed()
}

// deleteEntry forgets the entry with key k, and its translation.
func (s *session) deleteEntry(k translation.Key) {
	if err := s.history.Delete(k); err != nil {
		log.Print(err)
		return
	}
	s.cache.Remove(k)
	s.historyWin.stale = true
}

// clearHistory forgets every entry, and their translations.
func (s *session) clearHistory() {
	entries := s.history.Entries()
	if err := s.history.Clear(); err != nil {
		log.Print(err)
		return
	}
	for _, e := range entries {
		s.cache.Remove(e.Request.Key())
	}
	s.historyWin.stale = true
}
