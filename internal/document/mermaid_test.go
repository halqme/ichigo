package document

import (
	"slices"
	"strings"
	"testing"
)

func TestMermaidLabels(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
		want []string
	}{
		{"flowchart shapes and edges", `flowchart TD
    A[Start] --> B{Is it valid?}
    B -->|Yes| C(Show the page)
    B -- No --> D[(User database)]
    C --> E((Done)) & F[[Sub routine]]
    G>Flag] --> H{{Prepare}} --> I[/Input data/]
    J["Quoted (label)"]
    K --> L
`, []string{"Start", "Is it valid?", "Yes", "Show the page", "No", "User database", "Done", "Sub routine",
			"Flag", "Prepare", "Input data", "Quoted (label)"}},
		{"edge text", `graph LR
  A -. maybe later .-> B
  B == for sure ==> C
  C --- D
  D -- once --x E
`, []string{"maybe later", "for sure", "once"}},
		{"state diagram", `stateDiagram-v2
    [*] --> Idle
    state "Waiting for input" as Idle
    Idle --> Busy : User types
    Busy : Translating the text
    note right of Busy : Streams as it goes
    Busy --> [*]
`, []string{"Waiting for input", "User types", "Translating the text", "Streams as it goes"}},
		{"gantt", `gantt
    title Release plan
    dateFormat YYYY-MM-DD
    section Design
    Write the spec :a1, 2026-01-01, 7d
    Review :after a1, 3d
`, []string{"Release plan", "Design", "Write the spec", "Review"}},
		{"journey", `journey
    title Making tea
    section Kitchen
      Boil water: 5: Me
`, []string{"Making tea", "Kitchen", "Boil water"}},
		{"subgraphs", `graph LR
  subgraph one [Payment flow]
    a1
  end
  subgraph Checkout steps
  end
  subgraph two
  end
`, []string{"Payment flow", "Checkout steps"}},
		{"styling and comments are code", `graph TD
  %% A[not a label]
  classDef warn fill:#f96
  style A fill:#f9f
  click A "https://example.com" "Tooltip"
  A[Real]:::warn
`, []string{"Real"}},
		{"non-Latin ids", "graph TD\n  開始[はじめ] --> 終了\n", []string{"はじめ"}},
		{"sequence diagram", `sequenceDiagram
    participant A as Alice
    actor B
    A->>B: Hello Bob, how are you?
    B-->>A: Great!
    Note right of B: Bob thinks
    loop Every minute
        A-)B: ping
    end
    autonumber
`, []string{"Alice", "Hello Bob, how are you?", "Great!", "Bob thinks", "Every minute", "ping"}},
		{"pie chart", `pie title Pets adopted
    "Dogs" : 386
    "Cats" : 85
`, []string{"Pets adopted", "Dogs", "Cats"}},
		{"config block and comments before the type", "---\ntitle: x\n---\n%% c\ngraph TD\nA[Hi]\n", []string{"Hi"}},
		{"labels without letters stay", "graph TD\nA[123] --> B[OK]\n", []string{"OK"}},
		{"other diagrams have no labels", "classDiagram\n  Animal : +int age\n", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := ParseMermaid(tc.src)
			if got := d.Labels(); !slices.Equal(got, tc.want) {
				t.Errorf("Labels = %q\nwant %q", got, tc.want)
			}
			if got := d.Render(d.Labels()); got != tc.src {
				t.Errorf("Render(Labels()) = %q", got)
			}
		})
	}
}

func TestMermaidRenderKeepsTheSyntax(t *testing.T) {
	d := ParseMermaid("graph TD\n  A[Start] -->|Go| B[\"Say \"\"]\n  subgraph Main flow\n  end\n")
	got := d.Render([]string{"開始 (最初)", "進む|行く", `言う "やあ"`, "メイン（流れ）"})
	want := "graph TD\n  A[\"開始 (最初)\"] -->|\"進む|行く\"| B[\"言う #quot;やあ#quot;\"]\n  subgraph メイン（流れ）\n  end\n"
	if got != want {
		t.Errorf("Render =\n%s\nwant\n%s", got, want)
	}

	seq := ParseMermaid("sequenceDiagram\n  A->>B: Hi\n")
	if got := seq.Render([]string{"やあ; 元気？\n改行"}); got != "sequenceDiagram\n  A->>B: やあ#59; 元気？ 改行\n" {
		t.Errorf("sequence Render = %q", got)
	}

	gantt := ParseMermaid("gantt\n  Ship it :a1, 2026-01-01, 1d\n")
	if got := gantt.Render([]string{"出荷: 最終#1; 確認"}); got != "gantt\n  出荷： 最終＃1； 確認 :a1, 2026-01-01, 1d\n" {
		t.Errorf("gantt Render = %q", got)
	}

	// Missing translations keep the source.
	if got := ParseMermaid("graph TD\nA[One] --> B[Two]").Render([]string{"一"}); got != "graph TD\nA[一] --> B[Two]" {
		t.Errorf("short Render = %q", got)
	}
}

func TestMermaidLabelsAreWholeLines(t *testing.T) {
	// Labels are sent a line each, so none may contain a line break.
	d := ParseMermaid("graph TD\nA[One\nB[Two]\n")
	for _, l := range d.Labels() {
		if strings.Contains(l, "\n") {
			t.Errorf("label %q has a line break", l)
		}
	}
}
