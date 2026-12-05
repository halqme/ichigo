package app

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"ichigo/internal/config"
	"ichigo/internal/history"
	"ichigo/internal/selection"
)

// shown records what translating the selection showed.
type shown []string

func (s *shown) inQuick(text string, from history.Origin) {
	*s = append(*s, "quick: "+text+" from "+string(from))
}
func (s *shown) inMain(text string, from history.Origin) {
	*s = append(*s, "main: "+text+" from "+string(from))
}
func (s *shown) notice(message string) { *s = append(*s, "notice") }
func (s *shown) askAccessibility()     { *s = append(*s, "ask accessibility") }

func TestTheSelectionShowsWhereTheSettingSays(t *testing.T) {
	for out, want := range map[config.Output]string{
		config.OutputQuick: "quick: The quick brown fox. from selection",
		config.OutputMain:  "main: The quick brown fox. from selection",
	} {
		s := testSession(t)
		got := &shown{}
		s.shows, s.settings.SelectionOutput = got, out
		s.showSelection("The quick brown fox.", nil)
		if !slices.Equal(*got, []string{want}) {
			t.Errorf("with %q: %v, want %q", out, *got, want)
		}
	}
}

func TestNoSelectionOnlySaysSo(t *testing.T) {
	for name, read := range map[string]struct {
		text string
		err  error
	}{
		"nothing selected":            {"", nil},
		"only spaces selected":        {" \n\t", nil},
		"an app that tells none":      {"", selection.ErrNotExposed},
		"an app that does not answer": {"", fmt.Errorf("selection: AXError %d", -25204)},
		"a system without the API":    {"", errors.ErrUnsupported},
	} {
		s := testSession(t)
		got := &shown{}
		s.shows = got
		s.showSelection(read.text, read.err)
		if !slices.Equal(*got, []string{"notice"}) {
			t.Errorf("%s: %v, want only a notice", name, *got)
		}
		if s.main.input != "" || s.quick.tr.input != "" {
			t.Errorf("%s: the text changed to %q and %q", name, s.main.input, s.quick.tr.input)
		}
	}
}

func TestWithoutThePermissionTheUserIsAskedForIt(t *testing.T) {
	s := testSession(t)
	got := &shown{}
	s.shows = got
	s.showSelection("", selection.ErrNotTrusted)
	if !slices.Equal(*got, []string{"ask accessibility"}) {
		t.Errorf("%v, want only the request for the permission", *got)
	}
}

func TestThePanelKeepsATranslationOfTheSelectionAsSuch(t *testing.T) {
	url, _ := translationServer(t, map[string][]string{"fox": {"素早い", "茶色の狐。"}})
	s := testSession(t)
	s.settings.ServerURL, s.settings.Model, s.settings.TargetLang = url, "test/plamo-translate:Q4", "ja"
	q, m := s.quick.tr, &mainThread{}
	q.onMain = m.run

	m.run(func() { q.show("The quick brown fox.", history.Selection) })
	m.waitFor(t, "the end", ended(q))
	m.run(func() {
		got := s.history.Entries()
		if len(got) != 1 || got[0].Origin != history.Selection || got[0].Translation != "素早い茶色の狐。" {
			t.Errorf("kept %+v, error %q", got, q.err)
		}
	})
}
