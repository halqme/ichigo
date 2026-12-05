package app

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"ichigo/internal/config"
	"ichigo/internal/history"
	"ichigo/internal/translation"
)

func testSession(t *testing.T) *session {
	t.Helper()
	store, err := config.Load(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	hist, err := history.Load(filepath.Join(t.TempDir(), "history.json"))
	if err != nil {
		t.Fatal(err)
	}
	s := newSession(store, hist)
	s.settings.AutoTranslate = false
	return s
}

func TestTypedKeepsTheLatestText(t *testing.T) {
	s := testSession(t)
	s.typed(2, "ab")
	s.typed(1, "a") // sent before, arrived after
	if s.main.input != "ab" {
		t.Errorf("input = %q, want the later text", s.main.input)
	}
	s.typed(3, "abc")
	if s.main.input != "abc" {
		t.Errorf("input = %q", s.main.input)
	}
}

func TestRenamingAppliesTheNameTyped(t *testing.T) {
	s := testSession(t)
	s.settings = s.settings.AddPreset(config.Preset{Name: "技術"})
	s.loadPreset()

	s.presetName = "標準" // taken
	s.renamePreset()
	if s.settings.Preset != "標準 2" || s.presetName != "標準 2" {
		t.Errorf("renamed to %q, field shows %q", s.settings.Preset, s.presetName)
	}

	s.presetName = "  "
	s.renamePreset()
	if s.settings.Preset != "標準 2" || s.presetName != "標準 2" {
		t.Errorf("an empty name renamed to %q, field shows %q", s.settings.Preset, s.presetName)
	}
}

func TestSwitchingPresetsKeepsTheNameTyped(t *testing.T) {
	s := testSession(t)
	s.settings = s.settings.AddPreset(config.Preset{Name: "技術"})
	s.loadPreset()
	s.presetName = "製品"
	s.choosePreset(config.DefaultPresetName)
	if presetNames(s.settings) != "標準,製品 @標準" || s.presetName != config.DefaultPresetName {
		t.Errorf("after switching: %s, field %q", presetNames(s.settings), s.presetName)
	}
}

// startRun starts translating the input as translate does, without a
// request: the test streams the translation itself.
func startRun(s *session) *run {
	r := &run{t: s.main, req: translation.NewRequest(s.settings, s.main.input), from: s.main.from, cancel: func() {}}
	s.main.running, s.main.stale = r, true
	return r
}

func stored(s *session) (translation.Entry, bool) {
	return s.cache.Get(translation.NewRequest(s.settings, s.main.input).Key())
}

func TestAStoredTranslationShowsWithoutARequest(t *testing.T) {
	s := testSession(t)
	s.main.input = "The quick brown fox."
	r := startRun(s)
	s.main.addPiece(r, "素早い")
	s.main.addPiece(r, "茶色の狐。")
	s.main.finish(r, "pfnet/plamo-3-translate", nil)

	s.main.output, s.main.meta = "", ""
	s.main.translate()
	if s.main.running != nil {
		t.Fatal("translating again sent a request")
	}
	if s.main.output != "素早い茶色の狐。" || !s.main.cached || s.main.meta != "plamo-3-translate · 前回の訳" {
		t.Errorf("shows %q, cached %v, meta %q", s.main.output, s.main.cached, s.main.meta)
	}
}

func TestOnlyACleanFinishIsStored(t *testing.T) {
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
		r := startRun(s)
		s.main.addPiece(r, "素早い")
		end(s, r)
		if _, ok := stored(s); ok {
			t.Errorf("%s: the translation was stored", name)
		}
	}
}

func presetNames(s config.Settings) string {
	var n []string
	for _, p := range s.Presets {
		n = append(n, p.Name)
	}
	return strings.Join(n, ",") + " @" + s.Preset
}
