package plamo

import (
	"context"
	"strings"

	"ichigo/internal/document"
)

// chunkRunes bounds the prose sent in one request, so that a chunk, the
// previous one and its translation fit the model's context.
const chunkRunes = 1000

// TranslateDocument translates text with model and calls emit with the
// translation in order, as it is generated. Code blocks and front matter
// stay as they are, only the labels of Mermaid diagrams are translated,
// and whitespace between chunks is kept.
func (c *Client) TranslateDocument(ctx context.Context, model, text string, opt Options, emit func(string) error) error {
	send := func(s string) error {
		if s == "" {
			return nil
		}
		return emit(s)
	}
	opt = opt.resolve(text)
	var history []Turn
	for _, b := range document.Blocks(text) {
		switch b.Kind {
		case document.Verbatim:
			if err := send(b.Text); err != nil {
				return err
			}
		case document.Mermaid:
			d := document.ParseMermaid(b.Text)
			labels, err := c.translateLabels(ctx, model, d.Labels(), opt)
			if err != nil {
				return err
			}
			if err := send(d.Render(labels)); err != nil {
				return err
			}
		case document.Prose:
			for _, p := range document.Split(b.Text, chunkRunes) {
				if err := send(p.Lead); err != nil {
					return err
				}
				if p.Body != "" {
					var got strings.Builder
					err := c.Stream(ctx, model, p.Body, history, opt, func(d string) error {
						got.WriteString(d)
						return send(d)
					})
					if err != nil {
						return err
					}
					history = []Turn{{Source: p.Body, Translation: strings.TrimSpace(got.String())}}
				}
				if err := send(p.Trail); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// translateLabels translates short labels, a line each in one request; if
// the model does not answer with a line per label, it translates them one
// by one.
func (c *Client) translateLabels(ctx context.Context, model string, labels []string, opt Options) ([]string, error) {
	if len(labels) == 0 {
		return nil, nil
	}
	complete := func(text string) (string, error) {
		var b strings.Builder
		err := c.Stream(ctx, model, text, nil, opt, func(d string) error { b.WriteString(d); return nil })
		return strings.TrimSpace(b.String()), err
	}
	out, err := complete(strings.Join(labels, "\n"))
	if err != nil {
		return nil, err
	}
	if lines := strings.Split(out, "\n"); len(lines) == len(labels) {
		return lines, nil
	}
	translated := make([]string, len(labels))
	for i, l := range labels {
		if translated[i], err = complete(l); err != nil {
			return nil, err
		}
	}
	return translated, nil
}
