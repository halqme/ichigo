package plamo

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// TestServerTranslatesALongDocument translates a long Markdown document
// with a real server, which ICHIGO_SERVER names, as
// ICHIGO_SERVER=http://127.0.0.1:8080 go test ./internal/plamo -run Server -v
func TestServerTranslatesALongDocument(t *testing.T) {
	url := os.Getenv("ICHIGO_SERVER")
	if url == "" {
		t.Skip("ICHIGO_SERVER names no server")
	}
	c, err := NewClient(url, nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	ids, err := c.Models(ctx)
	if err != nil {
		t.Fatal(err)
	}
	model, ok := PickModel(ids)
	if !ok {
		t.Fatalf("no PlaMo Translate model among %q", ids)
	}

	section := "## Release notes\n\n" +
		"The translator now keeps code blocks as they are, and translates only the labels of diagrams. " +
		"Long documents are cut at paragraphs, and each part is translated with the one before it, so terms stay the same.\n\n" +
		"```go\n// a comment that stays English\nfmt.Println(\"hello\")\n```\n\n" +
		"```mermaid\nflowchart LR\n    A[Open the app] --> B{Is the server running?}\n    B -->|Yes| C[Translate]\n```\n\n"
	text := strings.Repeat(section, 40)

	var out strings.Builder
	start := time.Now()
	err = c.TranslateDocument(ctx, model, text, Options{TargetLang: "auto"}, func(s string) error {
		out.WriteString(s)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	got := out.String()
	t.Logf("%d runes in, %d out, in %s", utf8.RuneCountInString(text), utf8.RuneCountInString(got), time.Since(start).Round(time.Millisecond))
	if n := strings.Count(got, "// a comment that stays English"); n != 40 {
		t.Errorf("code blocks kept: %d of 40", n)
	}
	if n := strings.Count(got, "flowchart LR"); n != 40 {
		t.Errorf("diagrams kept: %d of 40", n)
	}
	if strings.Contains(got, "Open the app") || !isMostlyJapanese(got) {
		t.Errorf("not translated into Japanese:\n%.500s", got)
	}
}
