package app

import (
	"context"
	"errors"
	"testing"

	"ichigo/internal/history"
	"ichigo/internal/translation"
)

// translated runs a translation of the input that streams pieces, then
// ends as end says.
func translated(s *session, end func(*session, *run), pieces ...string) {
	r := startRun(s)
	for _, p := range pieces {
		s.main.addPiece(r, p)
	}
	end(s, r)
}

func finished(s *session, r *run) { s.main.finish(r, "pfnet/plamo-3-translate", nil) }

func TestAFinishedTranslationIsKeptWithItsOrigin(t *testing.T) {
	s := testSession(t)
	s.main.input, s.main.from = "The quick brown fox.", history.Clipboard
	translated(s, finished, "素早い", "茶色の狐。")

	got := s.history.Entries()
	if len(got) != 1 {
		t.Fatalf("%d entries", len(got))
	}
	e := got[0]
	if e.Request.Text != "The quick brown fox." || e.Translation != "素早い茶色の狐。" || e.Origin != history.Clipboard ||
		e.Model != "pfnet/plamo-3-translate" || e.Preset != s.settings.Preset || e.Time.IsZero() {
		t.Errorf("kept %+v", e)
	}

	s.typed(1, "The quick brown dog.")
	translated(s, finished, "素早い茶色の犬。")
	if e := s.history.Entries()[0]; e.Origin != history.Main {
		t.Errorf("typed text kept as from %q", e.Origin)
	}
}

func TestOnlyACleanFinishIsKept(t *testing.T) {
	for name, end := range map[string]func(*session, *run){
		"failed": func(s *session, r *run) {
			s.main.finish(r, "m", errors.New("サーバーエラー"))
		},
		"stopped": func(s *session, r *run) {
			s.main.stop()
			s.main.finish(r, "m", context.Canceled)
		},
		"stopped as it finished": func(s *session, r *run) {
			s.main.stop()
			s.main.finish(r, "m", nil)
		},
		"replaced": func(s *session, r *run) {
			startRun(s)
			s.main.finish(r, "m", nil)
		},
	} {
		s := testSession(t)
		s.main.input = "The quick brown fox."
		translated(s, end, "素早い")
		if n := len(s.history.Entries()); n != 0 {
			t.Errorf("%s: kept %d entries", name, n)
		}
	}
}

func TestNothingIsKeptWithTheHistoryOff(t *testing.T) {
	s := testSession(t)
	s.settings.History = false
	s.main.input = "The quick brown fox."
	translated(s, finished, "素早い茶色の狐。")
	if n := len(s.history.Entries()); n != 0 {
		t.Errorf("kept %d entries", n)
	}
}

func TestThePanelKeepsItsTranslationsAsQuick(t *testing.T) {
	s := testSession(t)
	q := s.quick.tr
	q.input = "The quick brown fox."
	r := &run{t: q, req: translation.NewRequest(s.settings, q.input), from: q.from, cancel: func() {}}
	q.running, q.stale = r, true
	q.addPiece(r, "素早い")
	q.moveTo(s.main) // opened in the main window as it runs
	s.main.addPiece(r, "茶色の狐。")
	s.main.finish(r, "pfnet/plamo-3-translate", nil)

	got := s.history.Entries()
	if len(got) != 1 || got[0].Origin != history.Quick || got[0].Translation != "素早い茶色の狐。" {
		t.Fatalf("kept %+v", got)
	}
	if s.main.from != history.Quick {
		t.Errorf("the text moved to the main window came from %q", s.main.from)
	}
}
