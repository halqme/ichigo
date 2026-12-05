package document

import (
	"strings"
	"testing"
)

func TestBlocks(t *testing.T) {
	const p, v, m = Prose, Verbatim, Mermaid
	for _, tc := range []struct {
		name string
		text string
		want []Block
	}{
		{"plain text", "Hello.\nWorld.", []Block{{p, "Hello.\nWorld."}}},
		{"code block", "Run:\n```go\nfmt.Println()\n```\nDone.\n",
			[]Block{{p, "Run:\n"}, {v, "```go\nfmt.Println()\n```\n"}, {p, "Done.\n"}}},
		{"tilde fence with a longer close", "~~~\ncode\n~~~~\ntext",
			[]Block{{v, "~~~\ncode\n~~~~\n"}, {p, "text"}}},
		{"a shorter fence does not close", "````\n```\nstill code\n````\n",
			[]Block{{v, "````\n```\nstill code\n````\n"}}},
		{"unclosed fence runs to the end", "a\n```\ncode\nmore",
			[]Block{{p, "a\n"}, {v, "```\ncode\nmore"}}},
		{"backticks in the info string are inline code", "```not` a fence\ntext",
			[]Block{{p, "```not` a fence\ntext"}}},
		{"mermaid", "```mermaid\ngraph TD\nA[Start]\n```\n",
			[]Block{{v, "```mermaid\n"}, {m, "graph TD\nA[Start]\n"}, {v, "```\n"}}},
		{"front matter", "---\ntitle: x\n---\n# Doc\n",
			[]Block{{v, "---\ntitle: x\n---\n"}, {p, "# Doc\n"}}},
		{"a rule later is prose", "text\n---\nmore\n", []Block{{p, "text\n---\nmore\n"}}},
		{"CRLF", "a\r\n```\r\nx\r\n```\r\nb", []Block{{p, "a\r\n"}, {v, "```\r\nx\r\n```\r\n"}, {p, "b"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := Blocks(tc.text)
			var joined strings.Builder
			for _, b := range got {
				joined.WriteString(b.Text)
			}
			if joined.String() != tc.text {
				t.Errorf("blocks join to %q", joined.String())
			}
			if len(got) != len(tc.want) {
				t.Fatalf("Blocks = %+v, want %+v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Errorf("block %d = %+v, want %+v", i, got[i], tc.want[i])
				}
			}
		})
	}
}
