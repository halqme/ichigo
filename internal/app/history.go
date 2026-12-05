package app

import (
	"log"
	"slices"
	"time"

	"ichigo/internal/history"
	"ichigo/internal/translation"
)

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

func (s *session) cacheHistory() {
	entries := s.history.Entries()
	for _, e := range slices.Backward(entries[:min(len(entries), cacheSize)]) {
		s.cache.Add(e.Request.Key(), translation.Entry{Text: e.Translation, Model: e.Model})
	}
}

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

func (s *session) deleteEntry(k translation.Key) {
	if err := s.history.Delete(k); err != nil {
		log.Print(err)
		return
	}
	s.cache.Remove(k)
	s.historyWin.stale = true
}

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
