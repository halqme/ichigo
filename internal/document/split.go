package document

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Piece is part of a text to translate: Lead and Trail are whitespace
// kept as is around Body, which is sent to the model ("" for a piece of
// whitespace only).
type Piece struct {
	Lead, Body, Trail string
}

// Split cuts text into pieces of at most about max runes of body, at line
// breaks where it can and at sentence ends inside long lines, so that
// each fits the model's context. Joining Lead+Body+Trail of the pieces
// gives text back.
func Split(text string, max int) []Piece {
	var pieces []Piece
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			pieces = append(pieces, trim(cur.String()))
			cur.Reset()
		}
	}
	for _, line := range strings.SplitAfter(text, "\n") {
		if line == "" {
			continue
		}
		n := utf8.RuneCountInString(line)
		if utf8.RuneCountInString(cur.String())+n <= max {
			cur.WriteString(line)
			continue
		}
		flush()
		if n <= max {
			cur.WriteString(line)
			continue
		}
		for _, part := range splitLong(line, max) {
			pieces = append(pieces, trim(part))
		}
	}
	flush()
	return pieces
}

// splitLong cuts a line longer than max after sentence ends, or anywhere
// when a sentence is longer than max.
func splitLong(line string, max int) []string {
	var parts []string
	var cur []rune
	lastEnd := -1
	for _, r := range line {
		cur = append(cur, r)
		if isSentenceEnd(r) {
			lastEnd = len(cur)
		}
		if len(cur) < max {
			continue
		}
		cut := len(cur)
		if lastEnd > 0 {
			cut = lastEnd
		}
		parts = append(parts, string(cur[:cut]))
		cur = append([]rune(nil), cur[cut:]...)
		lastEnd = -1
	}
	if len(cur) > 0 {
		parts = append(parts, string(cur))
	}
	return parts
}

func isSentenceEnd(r rune) bool {
	switch r {
	case '。', '！', '？', '.', '!', '?':
		return true
	}
	return false
}

func trim(s string) Piece {
	body := strings.TrimLeftFunc(s, unicode.IsSpace)
	lead := s[:len(s)-len(body)]
	trimmed := strings.TrimRightFunc(body, unicode.IsSpace)
	return Piece{Lead: lead, Body: trimmed, Trail: body[len(trimmed):]}
}
