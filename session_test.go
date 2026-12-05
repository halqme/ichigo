package main

import (
	"path/filepath"
	"testing"
)

func testSession(t *testing.T) *session {
	t.Helper()
	store, err := LoadSettings(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	s := newSession(store)
	s.settings.AutoTranslate = false
	return s
}

func TestTypedKeepsTheLatestText(t *testing.T) {
	s := testSession(t)
	s.typed(2, "ab")
	s.typed(1, "a") // sent before, arrived after
	if s.input != "ab" {
		t.Errorf("input = %q, want the later text", s.input)
	}
	s.typed(3, "abc")
	if s.input != "abc" {
		t.Errorf("input = %q", s.input)
	}
}

func TestRenamingAppliesTheNameTyped(t *testing.T) {
	s := testSession(t)
	s.settings = s.settings.addPreset(Preset{Name: "技術"})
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
	s.settings = s.settings.addPreset(Preset{Name: "技術"})
	s.loadPreset()
	s.presetName = "製品"
	s.choosePreset(DefaultPresetName)
	if names(s.settings) != "標準,製品 @標準" || s.presetName != DefaultPresetName {
		t.Errorf("after switching: %s, field %q", names(s.settings), s.presetName)
	}
}
