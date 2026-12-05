package config

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"ichigo/internal/plamo"
)

// Preset is a named glossary and context, which the user switches between,
// as one per project or field.
type Preset struct {
	Name     string       `json:"name"`
	Glossary []plamo.Term `json:"glossary"`
	// Context is reference text the model reads without translating it.
	Context string `json:"context"`
}

// DefaultPresetName names the preset of a fresh install.
const DefaultPresetName = "標準"

// normalizePresets keeps at least one preset, with unique names and
// filled-in glossary entries, and returns the name of an existing active
// preset.
func normalizePresets(presets []Preset, active string) ([]Preset, string) {
	out := make([]Preset, 0, max(len(presets), 1))
	for _, p := range presets {
		p.Name = uniqueName(out, strings.TrimSpace(p.Name))
		p.Glossary = cleanGlossary(p.Glossary)
		out = append(out, p)
	}
	if len(out) == 0 {
		out = append(out, Preset{Name: DefaultPresetName, Glossary: []plamo.Term{}})
	}
	if presetIndex(out, active) < 0 {
		active = out[0].Name
	}
	return out, active
}

func cleanGlossary(terms []plamo.Term) []plamo.Term {
	out := make([]plamo.Term, 0, len(terms))
	for _, t := range terms {
		t.Source, t.Target = strings.TrimSpace(t.Source), strings.TrimSpace(t.Target)
		if t.Source != "" && t.Target != "" {
			out = append(out, t)
		}
	}
	return out
}

func presetIndex(presets []Preset, name string) int {
	return slices.IndexFunc(presets, func(p Preset) bool { return p.Name == name })
}

// uniqueName returns name, or name with a number after it when a preset
// has it already.
func uniqueName(presets []Preset, name string) string {
	if name == "" {
		name = "プリセット"
	}
	candidate := name
	for n := 2; presetIndex(presets, candidate) >= 0; n++ {
		candidate = fmt.Sprintf("%s %d", name, n)
	}
	return candidate
}

// ActivePreset returns the preset translations use.
func (s Settings) ActivePreset() Preset {
	if i := presetIndex(s.Presets, s.Preset); i >= 0 {
		return s.Presets[i]
	}
	return Preset{}
}

// WithPreset returns s with p in place of the active preset.
func (s Settings) WithPreset(p Preset) Settings {
	s.Presets = slices.Clone(s.Presets)
	if i := presetIndex(s.Presets, s.Preset); i >= 0 {
		s.Presets[i] = p
	}
	return s
}

// AddPreset returns s with p added under a free name and made active.
func (s Settings) AddPreset(p Preset) Settings {
	p.Name = uniqueName(s.Presets, strings.TrimSpace(p.Name))
	s.Presets = append(slices.Clone(s.Presets), p)
	s.Preset = p.Name
	return s
}

// RenamePreset renames the active preset, keeping names unique.
func (s Settings) RenamePreset(name string) Settings {
	i := presetIndex(s.Presets, s.Preset)
	name = strings.TrimSpace(name)
	if i < 0 || name == "" || name == s.Preset {
		return s
	}
	others := slices.Delete(slices.Clone(s.Presets), i, i+1)
	s.Presets = slices.Clone(s.Presets)
	s.Presets[i].Name = uniqueName(others, name)
	s.Preset = s.Presets[i].Name
	return s
}

// DeletePreset removes the active preset; the one before it, or the
// default preset when none is left, becomes active.
func (s Settings) DeletePreset() Settings {
	i := presetIndex(s.Presets, s.Preset)
	if i < 0 {
		return s
	}
	s.Presets = slices.Delete(slices.Clone(s.Presets), i, i+1)
	s.Presets, s.Preset = normalizePresets(s.Presets, "")
	s.Preset = s.Presets[max(i-1, 0)].Name
	return s
}

// ReadPreset reads a preset from a file: JSON as WritePreset writes it, or
// a glossary of two columns, source and target, in CSV or TSV, named after
// the file.
func ReadPreset(path string) (Preset, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Preset{}, err
	}
	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	switch strings.ToLower(filepath.Ext(path)) {
	case ".csv":
		return readTable(b, ',', name)
	case ".tsv", ".txt":
		return readTable(b, '\t', name)
	}
	var p Preset
	if err := json.Unmarshal(b, &p); err != nil {
		return Preset{}, fmt.Errorf("プリセットを読めません: %w", err)
	}
	if strings.TrimSpace(p.Name) == "" {
		p.Name = name
	}
	p.Glossary = cleanGlossary(p.Glossary)
	return p, nil
}

// headers are first rows of tables that name their columns.
var headers = []string{"source", "原語", "原文", "term", "用語", "src"}

func readTable(b []byte, sep rune, name string) (Preset, error) {
	r := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))))
	r.Comma, r.FieldsPerRecord, r.LazyQuotes = sep, -1, true
	rows, err := r.ReadAll()
	if err != nil {
		return Preset{}, fmt.Errorf("用語集を読めません: %w", err)
	}
	if len(rows) > 0 && len(rows[0]) > 0 && slices.Contains(headers, strings.ToLower(strings.TrimSpace(rows[0][0]))) {
		rows = rows[1:]
	}
	p := Preset{Name: name}
	for _, row := range rows {
		if len(row) >= 2 {
			p.Glossary = append(p.Glossary, plamo.Term{Source: row[0], Target: row[1]})
		}
	}
	p.Glossary = cleanGlossary(p.Glossary)
	if len(p.Glossary) == 0 {
		return Preset{}, errors.New("用語集に「原語,訳語」の行がありません")
	}
	return p, nil
}

// WritePreset writes p to path: its glossary as a table for .csv and
// .tsv, the whole preset as JSON otherwise.
func WritePreset(path string, p Preset) error {
	var b []byte
	switch strings.ToLower(filepath.Ext(path)) {
	case ".csv", ".tsv":
		var buf bytes.Buffer
		w := csv.NewWriter(&buf)
		if strings.EqualFold(filepath.Ext(path), ".tsv") {
			w.Comma = '\t'
		}
		w.Write([]string{"source", "target"})
		for _, t := range p.Glossary {
			w.Write([]string{t.Source, t.Target})
		}
		w.Flush()
		b = buf.Bytes()
	default:
		var err error
		if b, err = json.MarshalIndent(p, "", "  "); err != nil {
			return err
		}
		b = append(b, '\n')
	}
	return os.WriteFile(path, b, 0o644)
}
