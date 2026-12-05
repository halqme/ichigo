// Package translation identifies a translation by what it depends on, and
// keeps finished translations in memory to show them again without a
// request.
package translation

import (
	"crypto/sha256"
	"encoding/json"
	"strings"

	"ichigo/internal/config"
	"ichigo/internal/plamo"
)

// Request is a text to translate and everything its translation depends
// on.
type Request struct {
	ServerURL string `json:"serverURL"`
	// Model is the model id; "" lets the server's PlaMo Translate model
	// translate.
	Model   string        `json:"model"`
	Text    string        `json:"text"`
	Options plamo.Options `json:"options"`
}

// NewRequest returns the request that translates text with settings and
// their active preset.
func NewRequest(settings config.Settings, text string) Request {
	p := settings.ActivePreset()
	return Request{
		ServerURL: settings.ServerURL,
		Model:     settings.Model,
		Text:      text,
		Options: plamo.Options{
			TargetLang: settings.TargetLang,
			SourceLang: settings.SourceLang,
			Form:       string(settings.Form),
			Glossary:   p.Glossary,
			Context:    p.Context,
		},
	}
}

// Key identifies a translation: requests with the same key ask the model
// for the same translation.
type Key [sha256.Size]byte

// Key returns the key of r. A blank context and an empty glossary count
// as none, as the request leaves them out.
func (r Request) Key() Key {
	o := r.Options
	if strings.TrimSpace(o.Context) == "" {
		o.Context = ""
	}
	if len(o.Glossary) == 0 {
		o.Glossary = nil
	}
	// Encoding the fields, rather than joining them, keeps them apart: no
	// text can pass for another field.
	b, err := json.Marshal([]any{
		r.ServerURL, r.Model, r.Text,
		o.SourceLang, o.TargetLang, o.Form, o.Glossary, o.Context,
	})
	if err != nil {
		panic(err) // strings and terms always encode
	}
	return sha256.Sum256(b)
}
