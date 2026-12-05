package config

import (
	"os"
	"path/filepath"
	"testing"

	"ichigo/internal/plamo"
)

func TestNormalizeDropsWhatTheModelRejects(t *testing.T) {
	s, err := Settings{
		ServerURL:  "10.0.0.1:8080/v1/",
		TargetLang: "EN",
		SourceLang: "en",
		Form:       FormPolite,
		Presets:    []Preset{{Name: " 技術 ", Glossary: []plamo.Term{{Source: " fox ", Target: "キツネ"}, {Source: "", Target: "x"}}}},
		Preset:     "missing",
	}.normalize()
	if err != nil {
		t.Fatal(err)
	}
	if s.ServerURL != "http://10.0.0.1:8080" || s.TargetLang != "en" || s.SourceLang != "" || s.Form != FormAny {
		t.Errorf("normalized to %+v", s)
	}
	if g := s.ActivePreset().Glossary; s.Preset != "技術" || len(g) != 1 || g[0].Source != "fox" {
		t.Errorf("presets = %+v, active %q", s.Presets, s.Preset)
	}

	s, _ = Settings{ServerURL: "x:1", TargetLang: "auto", SourceLang: "en"}.normalize()
	if s.SourceLang != "" {
		t.Errorf("auto target kept source %q", s.SourceLang)
	}
	s, _ = Settings{ServerURL: "x:1", TargetLang: "ja", Form: FormPlain}.normalize()
	if s.Form != FormPlain {
		t.Errorf("ja lost its form")
	}

	for _, bad := range []Settings{
		{ServerURL: "", TargetLang: "ja"},
		{ServerURL: "x:1", TargetLang: "Japanese"},
		{ServerURL: "x:1", TargetLang: "ja", Form: "casual"},
	} {
		if _, err := bad.normalize(); err == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
}

func TestSettingsStorePersists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "settings.json")
	st, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if st.Get().ServerURL != DefaultServerURL {
		t.Errorf("fresh store has %+v", st.Get())
	}
	want := Settings{ServerURL: "http://h:1", Model: "m", TargetLang: "zh-hans", SourceLang: "ja",
		Presets: []Preset{{Name: "a", Context: "ctx"}, {Name: "b"}}, Preset: "b"}
	if _, err := st.Set(want); err != nil {
		t.Fatal(err)
	}
	again, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	got := again.Get()
	if got.ServerURL != want.ServerURL || got.Model != "m" || got.TargetLang != "zh-hans" || got.SourceLang != "ja" || got.AutoTranslate ||
		len(got.Presets) != 2 || got.Preset != "b" || got.Presets[0].Context != "ctx" {
		t.Errorf("reloaded %+v", got)
	}

	if _, err := st.Set(Settings{ServerURL: ""}); err == nil {
		t.Error("saved invalid settings")
	}
	if st.Get().ServerURL != "http://h:1" {
		t.Error("invalid save changed the settings")
	}
	if err := os.WriteFile(path, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Error("loaded a broken file")
	}
}

func TestSettingsSavedBeforeTheHistoryKeepIt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"serverURL":"http://h:1","targetLang":"ja"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !st.Get().History {
		t.Error("the history is off")
	}
}

func TestTheSelectionShowsInTheQuickPanelUnlessSetOtherwise(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"serverURL": "http://h:1"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := st.Get().SelectionOutput; got != OutputQuick {
		t.Errorf("settings saved before the setting show the selection in %q", got)
	}

	next := st.Get()
	next.SelectionOutput = OutputMain
	if _, err := st.Set(next); err != nil {
		t.Fatal(err)
	}
	again, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := again.Get().SelectionOutput; got != OutputMain {
		t.Errorf("reloaded %q", got)
	}

	next.SelectionOutput = "menubar"
	if _, err := st.Set(next); err == nil {
		t.Error("saved an output there is not")
	}
}
