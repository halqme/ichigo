package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"

	"ichigo/internal/plamo"
)

// DefaultServerURL is the server used until the user picks another.
const DefaultServerURL = "http://127.0.0.1:8080"

// Form is the register of a Japanese translation.
type Form string

const (
	FormAny    Form = ""
	FormPolite Form = "polite" // です・ます
	FormPlain  Form = "plain"  // だ・である
)

// Settings are the user's preferences, kept across launches.
type Settings struct {
	// ServerURL is the llama.cpp server, such as "http://127.0.0.1:8080".
	ServerURL string `json:"serverURL"`
	// Model is the model id on the server; "" picks its PlaMo Translate
	// model.
	Model string `json:"model"`
	// TargetLang is a language code; "auto" switches between Japanese and
	// English.
	TargetLang string `json:"targetLang"`
	// SourceLang is a language code; "" detects it. Needs a concrete
	// TargetLang.
	SourceLang string `json:"sourceLang"`
	// Form applies when TargetLang is "ja".
	Form Form `json:"form"`
	// Presets are the glossaries and contexts to choose from.
	Presets []Preset `json:"presets"`
	// Preset names the preset translations use.
	Preset string `json:"preset"`
	// AutoTranslate translates while the user types.
	AutoTranslate bool `json:"autoTranslate"`
	// Preview shows the translation rendered as Markdown.
	Preview bool `json:"preview"`
}

func defaultSettings() Settings {
	s, _ := Settings{ServerURL: DefaultServerURL, TargetLang: "auto", AutoTranslate: true}.normalize()
	return s
}

var langCode = regexp.MustCompile(`^[a-z]{2,3}(-[a-z]{4})?$`)

// normalize validates s and resolves combinations the model rejects.
func (s Settings) normalize() (Settings, error) {
	u, err := plamo.NormalizeURL(s.ServerURL)
	if err != nil {
		return s, err
	}
	s.ServerURL = u
	s.Model = strings.TrimSpace(s.Model)
	s.TargetLang = strings.ToLower(strings.TrimSpace(s.TargetLang))
	s.SourceLang = strings.ToLower(strings.TrimSpace(s.SourceLang))
	if s.TargetLang == "" {
		s.TargetLang = "auto"
	}
	if s.TargetLang != "auto" && !langCode.MatchString(s.TargetLang) {
		return s, fmt.Errorf("翻訳先の言語コードが不正です: %q", s.TargetLang)
	}
	if s.SourceLang != "" && !langCode.MatchString(s.SourceLang) {
		return s, fmt.Errorf("翻訳元の言語コードが不正です: %q", s.SourceLang)
	}
	// The model detects the source only when it switches ja⇄en itself.
	if s.TargetLang == "auto" {
		s.SourceLang = ""
	}
	if s.SourceLang == s.TargetLang {
		s.SourceLang = ""
	}
	switch {
	case s.TargetLang != "ja":
		s.Form = FormAny
	case !slices.Contains([]Form{FormAny, FormPolite, FormPlain}, s.Form):
		return s, fmt.Errorf("文体が不正です: %q", s.Form)
	}
	s.Presets, s.Preset = normalizePresets(s.Presets, s.Preset)
	return s, nil
}

// SettingsStore owns the settings and the file they are saved in.
type SettingsStore struct {
	path string
	mu   sync.Mutex
	cur  Settings
}

// LoadSettings reads the settings at path, or starts from the defaults
// when there are none.
func LoadSettings(path string) (*SettingsStore, error) {
	st := &SettingsStore{path: path, cur: defaultSettings()}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return st, nil
	}
	if err != nil {
		return nil, err
	}
	s := defaultSettings()
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if st.cur, err = s.normalize(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return st, nil
}

// Get returns the current settings.
func (st *SettingsStore) Get() Settings {
	st.mu.Lock()
	defer st.mu.Unlock()
	s := st.cur
	s.Presets = slices.Clone(s.Presets)
	return s
}

// Set validates s, saves it and returns it as stored.
func (st *SettingsStore) Set(s Settings) (Settings, error) {
	s, err := s.normalize()
	if err != nil {
		return Settings{}, err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return Settings{}, err
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if err := writeFileAtomic(st.path, b); err != nil {
		return Settings{}, fmt.Errorf("設定を保存できません: %w", err)
	}
	st.cur = s
	return s, nil
}

func writeFileAtomic(path string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".settings-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
