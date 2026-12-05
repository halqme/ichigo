package history

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"ichigo/internal/plamo"
	"ichigo/internal/translation"
)

func entry(text, translated string) Entry {
	return Entry{
		Time:   time.Date(2026, 12, 5, 9, 30, 0, 0, time.UTC),
		Origin: Clipboard,
		Request: translation.Request{
			ServerURL: "http://127.0.0.1:8080",
			Text:      text,
			Options: plamo.Options{
				TargetLang: "ja", SourceLang: "en", Form: "polite",
				Glossary: []plamo.Term{{Source: "fox", Target: "キツネ"}}, Context: "絵本",
			},
		},
		Preset:      "動物",
		Translation: translated,
		Model:       "pfnet/plamo-3-translate",
	}
}

func load(t *testing.T, path string) *Store {
	t.Helper()
	st, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func add(t *testing.T, st *Store, e Entry) {
	t.Helper()
	if err := st.Add(e); err != nil {
		t.Fatal(err)
	}
}

func texts(st *Store) []string {
	var ts []string
	for _, e := range st.Entries() {
		ts = append(ts, e.Request.Text)
	}
	return ts
}

func TestTheSameTranslationIsOneEntryTheNewest(t *testing.T) {
	st := load(t, filepath.Join(t.TempDir(), "history.json"))
	add(t, st, entry("a", "あ"))
	add(t, st, entry("b", "い"))
	again := entry("a", "あ2")
	add(t, st, again)
	if got := fmt.Sprint(texts(st)); got != "[a b]" {
		t.Fatalf("entries = %s", got)
	}
	if e := st.Entries()[0]; e.Translation != "あ2" {
		t.Errorf("kept %q, not the newest", e.Translation)
	}

	other := entry("a", "ア")
	other.Request.Options.TargetLang = "ja-easy"
	add(t, st, other)
	if n := len(st.Entries()); n != 3 {
		t.Errorf("a translation under other conditions merged: %d entries", n)
	}
}

func TestTheOldestGoPastTheSize(t *testing.T) {
	st := load(t, filepath.Join(t.TempDir(), "history.json"))
	for i := range Size + 2 {
		add(t, st, entry(fmt.Sprint(i), "訳"))
	}
	ts := texts(st)
	if len(ts) != Size || ts[0] != fmt.Sprint(Size+1) || ts[Size-1] != "2" {
		t.Errorf("%d entries, from %s to %s", len(ts), ts[0], ts[len(ts)-1])
	}

	add(t, st, entry("100", "訳")) // already kept: moves up, without growing
	if ts := texts(st); len(ts) != Size || ts[0] != "100" || ts[Size-1] != "2" {
		t.Errorf("%d entries, from %s to %s", len(ts), ts[0], ts[len(ts)-1])
	}
}

func TestTheHistoryOutlivesTheStore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "history.json")
	st := load(t, path)
	if len(st.Entries()) != 0 {
		t.Fatal("a fresh history has entries")
	}
	want := entry("The quick brown fox.", "素早い茶色の狐。")
	add(t, st, entry("gone", "消える"))
	add(t, st, want)
	add(t, st, entry("kept", "残る"))
	if err := st.Delete(entry("gone", "").Request.Key()); err != nil {
		t.Fatal(err)
	}

	got := load(t, path).Entries()
	if len(got) != 2 || got[0].Request.Text != "kept" {
		t.Fatalf("reloaded %d entries", len(got))
	}
	e := got[1]
	if !e.Time.Equal(want.Time) || e.Origin != Clipboard || e.Preset != "動物" ||
		e.Translation != want.Translation || e.Model != want.Model || e.Request.Key() != want.Request.Key() {
		t.Errorf("reloaded %+v", e)
	}

	if err := st.Clear(); err != nil {
		t.Fatal(err)
	}
	if n := len(load(t, path).Entries()); n != 0 {
		t.Errorf("%d entries left after clearing", n)
	}
}

func TestABrokenFileStartsAnEmptyHistory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	if err := os.WriteFile(path, []byte(`[{"time":`), 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := Load(path)
	if err == nil {
		t.Error("loaded a broken file")
	}
	if len(st.Entries()) != 0 {
		t.Error("a broken file left entries")
	}
	add(t, st, entry("a", "あ"))
	if ts := texts(load(t, path)); len(ts) != 1 || ts[0] != "a" {
		t.Errorf("after a broken file, saved %v", ts)
	}
}

func TestAFailedSaveKeepsTheHistory(t *testing.T) {
	dir := t.TempDir()
	st := load(t, filepath.Join(dir, "history.json"))
	add(t, st, entry("a", "あ"))
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(dir, 0o700) })
	if err := st.Add(entry("b", "い")); err == nil {
		t.Skip("the directory is still writable") // as for root
	}
	if err := st.Clear(); err == nil {
		t.Error("cleared without saving")
	}
	if ts := texts(st); len(ts) != 1 || ts[0] != "a" {
		t.Errorf("after failed saves, entries = %v", ts)
	}
}
