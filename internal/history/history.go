// Package history keeps finished translations across launches, to look
// back on them and open them again.
package history

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"sync"
	"time"

	"ichigo/internal/config"
	"ichigo/internal/translation"
)

// Size is the most translations a history keeps; past it, the oldest go.
const Size = 500

// Origin is where the text of a translation came from.
type Origin string

const (
	Main      Origin = "main"      // typed or pasted in the main window
	Clipboard Origin = "clipboard" // the shortcut translating the clipboard
	URL       Origin = "url"       // an ichigo:// link
	File      Origin = "file"      // a text file opened with the app
	Quick     Origin = "quick"     // the quick translation panel
	Selection Origin = "selection" // the text selected in another app
)

// Entry is a finished translation.
type Entry struct {
	Time   time.Time `json:"time"`
	Origin Origin    `json:"origin"`
	// Request is the text and what its translation depended on.
	Request translation.Request `json:"request"`
	// Preset names the preset whose glossary and context it used.
	Preset      string `json:"preset"`
	Translation string `json:"translation"`
	// Model is the id of the model that translated it.
	Model string `json:"model"`
}

// Store keeps the history and the file it is saved in, newest first, one
// entry per translation.Key. It is safe for concurrent use.
type Store struct {
	path    string
	mu      sync.Mutex
	entries []Entry
	keys    []translation.Key // keys[i] is entries[i]'s
}

// Load reads the history at path. Without a file there, it starts empty;
// with one it cannot read, it starts empty as well, and returns the
// error.
func Load(path string) (*Store, error) {
	st := &Store{path: path}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return st, nil
	}
	if err != nil {
		return st, err
	}
	var entries []Entry
	if err := json.Unmarshal(b, &entries); err != nil {
		return st, fmt.Errorf("%s: %w", path, err)
	}
	for _, e := range entries {
		k := e.Request.Key()
		if len(st.entries) < Size && !slices.Contains(st.keys, k) {
			st.entries, st.keys = append(st.entries, e), append(st.keys, k)
		}
	}
	return st, nil
}

// Entries returns the history, newest first.
func (st *Store) Entries() []Entry {
	st.mu.Lock()
	defer st.mu.Unlock()
	return slices.Clone(st.entries)
}

// Add saves e as the newest entry, in place of the one with the same key,
// and forgets the oldest past Size.
func (st *Store) Add(e Entry) error {
	k := e.Request.Key()
	st.mu.Lock()
	defer st.mu.Unlock()
	entries, keys := slices.Clone(st.entries), slices.Clone(st.keys)
	if i := slices.Index(keys, k); i >= 0 {
		entries, keys = slices.Delete(entries, i, i+1), slices.Delete(keys, i, i+1)
	}
	entries, keys = slices.Insert(entries, 0, e), slices.Insert(keys, 0, k)
	if len(entries) > Size {
		entries, keys = entries[:Size], keys[:Size]
	}
	return st.save(entries, keys)
}

// Delete forgets the entry with key k.
func (st *Store) Delete(k translation.Key) error {
	st.mu.Lock()
	defer st.mu.Unlock()
	i := slices.Index(st.keys, k)
	if i < 0 {
		return nil
	}
	entries := slices.Delete(slices.Clone(st.entries), i, i+1)
	keys := slices.Delete(slices.Clone(st.keys), i, i+1)
	return st.save(entries, keys)
}

// Clear forgets every entry.
func (st *Store) Clear() error {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.save(nil, nil)
}

// save writes entries, then keeps them; on a failure, the history stays
// as it was.
func (st *Store) save(entries []Entry, keys []translation.Key) error {
	b, err := json.Marshal(entries)
	if err != nil {
		return err
	}
	if err := config.WriteFileAtomic(st.path, b); err != nil {
		return fmt.Errorf("履歴を保存できません: %w", err)
	}
	st.entries, st.keys = entries, keys
	return nil
}
