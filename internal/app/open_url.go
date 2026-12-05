package app

import (
	"log"
	"net/url"
	"strings"

	"github.com/egoist/mygo"

	"ichigo/internal/history"
)

// translateURL returns the text of an ichigo://translate?text=... URL and
// reports whether raw is such a URL with some text. Other URLs are not
// handled.
func translateURL(raw string) (text string, ok bool) {
	u, err := url.Parse(raw)
	if err != nil || !strings.EqualFold(u.Scheme, "ichigo") || !strings.EqualFold(u.Host, "translate") || u.Path != "" {
		return "", false
	}
	text = u.Query().Get("text")
	if strings.TrimSpace(text) == "" {
		return "", false
	}
	return text, true
}

// openURL translates the text of an ichigo:// URL the app is asked to open,
// once the app is ready: a URL the app is launched with arrives before
// that. It ignores the other URLs.
func (s *session) openURL(raw string) {
	text, ok := translateURL(raw)
	if !ok {
		log.Printf("ignored a URL the app does not handle")
		return
	}
	mygo.App.WhenReady(func() { s.showText(text, history.URL) })
}
