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
	Time        time.Time           `json:"time"`
	Origin      Origin              `json:"origin"`
	Request     translation.Request `json:"request"`
	Preset      string              `json:"preset"`
	Translation string              `json:"translation"`
	Model       string              `json:"model"`
}

// Store keeps the history and the file it is saved in, newest first, one
// entry per translation.Key. It is safe for concurrent use.
type Store struct {
	path    string
	mu      sync.Mutex
	entries []keyed
}

type keyed struct {
	key translation.Key
	Entry
}

func indexOf(entries []keyed, k translation.Key) int {
	return slices.IndexFunc(entries, func(e keyed) bool { return e.key == k })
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
		if len(st.entries) < Size && indexOf(st.entries, k) < 0 {
			st.entries = append(st.entries, keyed{k, e})
		}
	}
	return st, nil
}

// Entries returns the history, newest first.
func (st *Store) Entries() []Entry {
	st.mu.Lock()
	defer st.mu.Unlock()
	entries := make([]Entry, len(st.entries))
	for i, e := range st.entries {
		entries[i] = e.Entry
	}
	return entries
}

// Add saves e as the newest entry, in place of the one with the same key,
// and forgets the oldest past Size.
func (st *Store) Add(e Entry) error {
	k := e.Request.Key()
	st.mu.Lock()
	defer st.mu.Unlock()
	entries := slices.Clone(st.entries)
	if i := indexOf(entries, k); i >= 0 {
		entries = slices.Delete(entries, i, i+1)
	}
	entries = slices.Insert(entries, 0, keyed{k, e})
	if len(entries) > Size {
		entries = entries[:Size]
	}
	return st.save(entries)
}

// Delete forgets the entry with key k.
func (st *Store) Delete(k translation.Key) error {
	st.mu.Lock()
	defer st.mu.Unlock()
	i := indexOf(st.entries, k)
	if i < 0 {
		return nil
	}
	return st.save(slices.Delete(slices.Clone(st.entries), i, i+1))
}

// Clear forgets every entry.
func (st *Store) Clear() error {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.save(nil)
}

// save writes entries, then keeps them; on a failure, the history stays
// as it was.
func (st *Store) save(entries []keyed) error {
	plain := make([]Entry, len(entries))
	for i, e := range entries {
		plain[i] = e.Entry
	}
	b, err := json.Marshal(plain)
	if err != nil {
		return err
	}
	if err := config.WriteFileAtomic(st.path, b); err != nil {
		return fmt.Errorf("履歴を保存できません: %w", err)
	}
	st.entries = entries
	return nil
}
