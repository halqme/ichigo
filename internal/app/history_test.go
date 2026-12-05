package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"ichigo/internal/history"
	"ichigo/internal/plamo"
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

// keep translates text into tr, finishing cleanly.
func keep(s *session, text, tr string) {
	s.main.input = text
	translated(s, finished, tr)
}

func TestAKeptTranslationShowsWithoutARequestAfterARestart(t *testing.T) {
	s := testSession(t)
	keep(s, "The quick brown fox.", "素早い茶色の狐。")

	again := newSession(s.store, s.history)
	again.settings.AutoTranslate = false
	m := again.main
	m.input = "The quick brown fox."
	m.translate()
	if m.running != nil {
		t.Fatal("translating again sent a request")
	}
	if m.output != "素早い茶色の狐。" || !m.cached {
		t.Errorf("shows %q, cached %v", m.output, m.cached)
	}
}

func TestTheSearchFindsTheTextOrItsTranslation(t *testing.T) {
	s := testSession(t)
	keep(s, "The quick brown fox.", "素早い茶色の狐。")
	keep(s, "A lazy dog.", "怠け者の犬。")
	keep(s, "Hello.", "こんにちは。")
	for query, want := range map[string]string{
		"":      "Hello.,A lazy dog.,The quick brown fox.",
		"FOX":   "The quick brown fox.",
		" 犬 ":   "A lazy dog.",
		"猫":     "",
		"quick": "The quick brown fox.",
	} {
		s.historyWin.query = query
		s.findHistory()
		var got []string
		for _, e := range s.historyWin.shown {
			got = append(got, e.Request.Text)
		}
		if g := strings.Join(got, ","); g != want {
			t.Errorf("%q finds %q", query, g)
		}
		if s.historyWin.total != 3 {
			t.Errorf("%q: total %d", query, s.historyWin.total)
		}
	}
}

func TestADeletedEntryDoesNotShowAgain(t *testing.T) {
	s := testSession(t)
	keep(s, "The quick brown fox.", "素早い茶色の狐。")
	keep(s, "A lazy dog.", "怠け者の犬。")
	fox := translation.NewRequest(s.settings, "The quick brown fox.").Key()

	s.deleteEntry(fox)
	if n := len(s.history.Entries()); n != 1 {
		t.Errorf("%d entries after deleting one", n)
	}
	if _, ok := s.cache.Get(fox); ok {
		t.Error("the deleted translation still shows without a request")
	}

	s.clearHistory()
	if n := len(s.history.Entries()); n != 0 {
		t.Errorf("%d entries after clearing", n)
	}
	if _, ok := stored(s); ok { // the dog, the input
		t.Error("a cleared translation still shows without a request")
	}
}

func TestTheHistoryWindowSearchesAndDeletes(t *testing.T) {
	s := testSession(t)
	keep(s, "The quick brown fox.", "素早い茶色の狐。")
	keep(s, "A lazy dog.", "怠け者の犬。")
	s.findHistory()
	tt := ui.NewTester(s.historyView, 560, 400)
	if !tt.HasText("素早い茶色の狐。") || !tt.HasText("2 件") {
		t.Fatalf("texts %q", tt.Texts())
	}

	if err := tt.Click("履歴を検索"); err != nil {
		t.Fatal(err)
	}
	tt.Type("dog")
	if tt.HasText("The quick brown fox.") || !tt.HasText("A lazy dog.") || !tt.HasText("1 件") {
		t.Errorf("searching dog shows %q", tt.Texts())
	}

	if err := tt.RightClick("A lazy dog."); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("削除"); err != nil {
		t.Fatal(err)
	}
	if es := s.history.Entries(); len(es) != 1 || es[0].Request.Text != "The quick brown fox." {
		t.Errorf("after deleting the dog, %d entries", len(es))
	}
	if !tt.HasText("見つかりません") {
		t.Errorf("an empty search shows %q", tt.Texts())
	}
}

func TestEntriesShowBriefly(t *testing.T) {
	now := time.Date(2026, 12, 5, 18, 0, 0, 0, time.Local)
	for at, want := range map[time.Time]string{
		time.Date(2026, 12, 5, 9, 5, 0, 0, time.Local):   "09:05",
		time.Date(2026, 12, 4, 23, 59, 0, 0, time.Local): "12月4日",
		time.Date(2025, 12, 5, 9, 5, 0, 0, time.Local):   "2025年12月5日",
	} {
		if got := formatTime(at, now); got != want {
			t.Errorf("%v shows as %q, want %q", at, got, want)
		}
	}

	if got := preview("  first line\n\n\tsecond  "); got != "first line second" {
		t.Errorf("preview = %q", got)
	}
	if got := []rune(preview(strings.Repeat("あ", 300))); len(got) != 200 {
		t.Errorf("the preview of 300 characters has %d", len(got))
	}

	for _, c := range []struct {
		o    plamo.Options
		want string
	}{
		{plamo.Options{TargetLang: "auto"}, "日⇄英"},
		{plamo.Options{TargetLang: "ja"}, "自動 → 日本語"},
		{plamo.Options{TargetLang: "zh-hans", SourceLang: "en"}, "英語 → 中国語（簡体字）"},
	} {
		if got := direction(c.o); got != c.want {
			t.Errorf("%+v shows as %q", c.o, got)
		}
	}
}
