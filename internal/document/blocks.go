// Package document splits text to translate into the parts a translation
// model should see and the parts it must leave alone.
package document

import (
	"regexp"
	"strings"
)

// Kind tells how a block is translated.
type Kind int

const (
	// Prose is translated as a whole; the model keeps inline Markdown,
	// headings, lists and tables by itself.
	Prose Kind = iota
	// Verbatim is kept as is: code, fences, front matter.
	Verbatim
	// Mermaid is the source of a Mermaid diagram, whose labels alone are
	// translated (see ParseMermaid).
	Mermaid
)

// Block is a part of a text. Concatenating the blocks of Blocks gives the
// text back.
type Block struct {
	Kind Kind
	Text string
}

var (
	fenceOpen   = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})(.*)$")
	frontMatter = regexp.MustCompile(`^(---|\+\+\+)[ \t]*\r?\n`)
)

// Blocks cuts text into prose, the code blocks fenced with ``` or ~~~
// and YAML or TOML front matter at its start, which stay verbatim, and
// Mermaid diagrams, whose fences stay verbatim.
func Blocks(text string) []Block {
	var blocks []Block
	add := func(k Kind, s string) {
		if s == "" {
			return
		}
		if n := len(blocks); n > 0 && blocks[n-1].Kind == k && k != Mermaid {
			blocks[n-1].Text += s
			return
		}
		blocks = append(blocks, Block{k, s})
	}

	lines := strings.SplitAfter(text, "\n")
	i := 0
	if m := frontMatter.FindStringSubmatch(text); m != nil {
		for j := 1; j < len(lines); j++ {
			if strings.TrimRight(lines[j], " \t\r\n") == m[1] {
				add(Verbatim, strings.Join(lines[:j+1], ""))
				i = j + 1
				break
			}
		}
	}
	for i < len(lines) {
		m := fenceOpen.FindStringSubmatch(strings.TrimRight(lines[i], "\r\n"))
		if m == nil || (m[1][0] == '`' && strings.Contains(m[2], "`")) {
			add(Prose, lines[i])
			i++
			continue
		}
		// A fence runs to its closing fence, or to the end of the text.
		end := len(lines)
		for j := i + 1; j < len(lines); j++ {
			if closesFence(lines[j], m[1]) {
				end = j
				break
			}
		}
		add(Verbatim, lines[i])
		body := strings.Join(lines[i+1:min(end, len(lines))], "")
		if fields := strings.Fields(m[2]); len(fields) > 0 && strings.EqualFold(fields[0], "mermaid") {
			add(Mermaid, body)
		} else {
			add(Verbatim, body)
		}
		if end < len(lines) {
			add(Verbatim, lines[end])
		}
		i = end + 1
	}
	return blocks
}

func closesFence(line, open string) bool {
	s := strings.TrimRight(line, " \t\r\n")
	t := strings.TrimLeft(s, " ")
	if len(s)-len(t) > 3 || len(t) < len(open) {
		return false
	}
	return strings.Trim(t, open[:1]) == ""
}
