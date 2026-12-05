package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"ichigo/internal/plamo"
)

func names(s Settings) string {
	var n []string
	for _, p := range s.Presets {
		n = append(n, p.Name)
	}
	return strings.Join(n, ",") + " @" + s.Preset
}

func TestFreshSettingsHaveTheDefaultPreset(t *testing.T) {
	if got := names(defaultSettings()); got != DefaultPresetName+" @"+DefaultPresetName {
		t.Errorf("fresh settings: %s", got)
	}
}

func TestPresetOperations(t *testing.T) {
	s, _ := Settings{ServerURL: "x:1", Presets: []Preset{{Name: "a"}, {Name: "a"}, {Name: "b"}}, Preset: "b"}.normalize()
	if got := names(s); got != "a,a 2,b @b" {
		t.Fatalf("normalized: %s", got)
	}
	s = s.addPreset(Preset{Name: "b"})
	if got := names(s); got != "a,a 2,b,b 2 @b 2" {
		t.Errorf("after add: %s", got)
	}
	s = s.renamePreset("a")
	if got := names(s); got != "a,a 2,b,a 3 @a 3" {
		t.Errorf("after rename to a taken name: %s", got)
	}
	s = s.withPreset(Preset{Name: "a 3", Context: "ctx"})
	if s.activePreset().Context != "ctx" {
		t.Errorf("withPreset did not change the active preset: %+v", s.activePreset())
	}
	s = s.deletePreset()
	if got := names(s); got != "a,a 2,b @b" {
		t.Errorf("after delete: %s", got)
	}
	for range 3 {
		s = s.deletePreset()
	}
	if got := names(s); got != DefaultPresetName+" @"+DefaultPresetName {
		t.Errorf("deleting every preset leaves %s", got)
	}
}

func TestPresetOperationsLeaveTheOriginal(t *testing.T) {
	s := defaultSettings()
	before := names(s)
	_ = s.addPreset(Preset{Name: "x"}).renamePreset("y").deletePreset()
	_ = s.withPreset(Preset{Name: DefaultPresetName, Context: "changed"})
	if names(s) != before || s.activePreset().Context != "" {
		t.Errorf("settings changed: %s %+v", names(s), s.Presets)
	}
}

func TestPresetFilesRoundTrip(t *testing.T) {
	dir := t.TempDir()
	p := Preset{Name: "製品", Glossary: []plamo.Term{{Source: "fox", Target: "キツネ"}, {Source: "a, b", Target: "\"q\""}}, Context: "メモ"}

	json := filepath.Join(dir, "x.json")
	if err := WritePreset(json, p); err != nil {
		t.Fatal(err)
	}
	if got, err := ReadPreset(json); err != nil || !reflect.DeepEqual(got, p) {
		t.Errorf("JSON read back %+v, %v", got, err)
	}

	for _, ext := range []string{".csv", ".tsv"} {
		path := filepath.Join(dir, "用語"+ext)
		if err := WritePreset(path, p); err != nil {
			t.Fatal(err)
		}
		got, err := ReadPreset(path)
		if err != nil || got.Name != "用語" || !reflect.DeepEqual(got.Glossary, p.Glossary) {
			t.Errorf("%s read back %+v, %v", ext, got, err)
		}
	}
}

func TestReadPresetFromSpreadsheets(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	// Excel's CSV: a BOM, a header row, CRLF, extra columns and blank rows.
	p, err := ReadPreset(write("excel.csv", "\xef\xbb\xbf原語,訳語,メモ\r\nfox,キツネ,動物\r\n,\r\ndog , 犬\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := []plamo.Term{{Source: "fox", Target: "キツネ"}, {Source: "dog", Target: "犬"}}
	if !reflect.DeepEqual(p.Glossary, want) {
		t.Errorf("glossary = %+v", p.Glossary)
	}
	if _, err := ReadPreset(write("empty.tsv", "only one column\n")); err == nil {
		t.Error("read a table without terms")
	}
	if _, err := ReadPreset(write("broken.json", "{")); err == nil {
		t.Error("read broken JSON")
	}
}
