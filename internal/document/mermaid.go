package document

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Diagram is the source of a Mermaid diagram cut into code and the labels
// people read: node, edge and subgraph labels of flowcharts, messages,
// notes, aliases and block titles of sequence diagrams, descriptions and
// transitions of state diagrams, titles, sections and tasks of Gantt
// charts and journeys, and the title and slices of pie charts. Other
// kinds of diagrams, whose text is mostly identifiers, have no labels
// here.
type Diagram struct {
	spans []span
}

type span struct {
	text string
	// label marks text to translate, and how to write its translation.
	label  bool
	escape func(string) string
}

// Labels returns the labels to translate, in order.
func (d Diagram) Labels() []string {
	var labels []string
	for _, s := range d.spans {
		if s.label {
			labels = append(labels, s.text)
		}
	}
	return labels
}

// Render returns the source with labels replaced by translations, given in
// the order of Labels and escaped so the diagram still parses.
func (d Diagram) Render(translations []string) string {
	var b strings.Builder
	i := 0
	for _, s := range d.spans {
		if !s.label {
			b.WriteString(s.text)
			continue
		}
		t := s.text
		if i < len(translations) {
			t = strings.Join(strings.Fields(translations[i]), " ")
		}
		i++
		b.WriteString(s.escape(t))
	}
	return b.String()
}

type diagramBuilder struct {
	spans []span
}

func (d *diagramBuilder) code(s string) {
	if s == "" {
		return
	}
	if n := len(d.spans); n > 0 && !d.spans[n-1].label {
		d.spans[n-1].text += s
		return
	}
	d.spans = append(d.spans, span{text: s})
}

// label adds text, as a label when it has words to translate.
func (d *diagramBuilder) label(s string, escape func(string) string) {
	if !strings.ContainsFunc(s, unicode.IsLetter) {
		d.code(s)
		return
	}
	d.spans = append(d.spans, span{text: s, label: true, escape: escape})
}

// labelLine adds a line whose regexp groups are code, label, code.
func (d *diagramBuilder) labelLine(m []string, escape func(string) string) {
	d.code(m[1])
	d.label(m[2], escape)
	d.code(m[3])
}

var (
	mermaidComment = regexp.MustCompile(`^\s*(%%.*)?$`)
	mermaidType    = regexp.MustCompile(`^\s*([A-Za-z][A-Za-z0-9-]*)`)
)

// ParseMermaid finds the labels in the source of a diagram.
func ParseMermaid(src string) Diagram {
	var d diagramBuilder
	var parse func(line string, d *diagramBuilder)
	inConfig := false
	for i, raw := range strings.SplitAfter(src, "\n") {
		line := strings.TrimRight(raw, "\r\n")
		eol := raw[len(line):]
		switch {
		case parse != nil:
			parse(line, &d)
		case i == 0 && strings.TrimSpace(line) == "---", inConfig:
			// A diagram may start with a YAML config block.
			inConfig = !(inConfig && strings.TrimSpace(line) == "---")
			d.code(line)
		case mermaidComment.MatchString(line):
			d.code(line)
		default:
			kind := ""
			if m := mermaidType.FindStringSubmatch(line); m != nil {
				kind = m[1]
			}
			switch kind {
			case "graph", "flowchart", "flowchart-elk":
				parse = parseFlowchartLine
				d.code(line)
			case "sequenceDiagram":
				parse = parseSequenceLine
				d.code(line)
			case "pie":
				parse = parsePieLine
				parse(line, &d)
			case "stateDiagram", "stateDiagram-v2":
				parse = parseStateLine
				d.code(line)
			case "gantt", "journey":
				parse = parseTaskLine
				d.code(line)
			default:
				parse = func(line string, d *diagramBuilder) { d.code(line) }
				d.code(line)
			}
		}
		d.code(eol)
	}
	return Diagram{spans: d.spans}
}

// Flowcharts.

var (
	flowCode     = regexp.MustCompile(`^\s*(%%|classDef\s|class\s|style\s|linkStyle\s|click\s|direction\s|end\s*$)`)
	flowSubgraph = regexp.MustCompile(`^(\s*subgraph\s+)(.*?)(\s*)$`)
	flowTitled   = regexp.MustCompile(`^(\S+\s*\[)(.*)(\]\s*)$`)
	// flowEdgeText is the text of an edge written inside it, as the
	// "text" of A -- text --> B, A -. text .-> B and A == text ==> B.
	flowEdgeText = regexp.MustCompile(`^(--|==|-\.)( +)([^-=.|>\s][^|]*?)( +)(-{2,}[>xo]|-{3,}|={2,}[>xo]|={3,}|\.-+[>xo]?)`)
	// Shapes, longest opening first; a shape may close in several ways.
	flowShapes = []struct {
		open   string
		closes []string
	}{
		{"(((", []string{")))"}},
		{"([", []string{"])"}},
		{"[[", []string{"]]"}},
		{"[(", []string{")]"}},
		{"((", []string{"))"}},
		{"{{", []string{"}}"}},
		{"[/", []string{"/]", `\]`}},
		{`[\`, []string{`\]`, "/]"}},
		{"[", []string{"]"}},
		{"(", []string{")"}},
		{"{", []string{"}"}},
		{">", []string{"]"}},
	}
)

func isIDRune(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }

func parseFlowchartLine(line string, d *diagramBuilder) {
	if flowCode.MatchString(line) {
		d.code(line)
		return
	}
	if m := flowSubgraph.FindStringSubmatch(line); m != nil {
		d.code(m[1])
		switch t := flowTitled.FindStringSubmatch(m[2]); {
		case t != nil:
			d.code(t[1])
			flowLabel(t[2], d)
			d.code(t[3])
		case strings.ContainsAny(m[2], " \t"):
			d.label(m[2], escapeFlowTitle)
		default:
			d.code(m[2])
		}
		d.code(m[3])
		return
	}
	done := 0 // line[:done] is added
	for p := 0; p < len(line); {
		r, size := utf8.DecodeRuneInString(line[p:])
		switch {
		case r == '-' || r == '=':
			// An edge's text between its dashes: A -- text --> B.
			if m := flowEdgeText.FindStringSubmatchIndex(line[p:]); m != nil {
				d.code(line[done : p+m[5]])
				d.label(line[p+m[6]:p+m[7]], escapeFlowLabel)
				done, p = p+m[7], p+m[7]
				continue
			}
		case r == '|':
			if q := strings.IndexByte(line[p+1:], '|'); q >= 0 {
				d.code(line[done : p+1])
				flowLabel(line[p+1:p+1+q], d)
				done, p = p+1+q, p+2+q
				continue
			}
		case isIDRune(r):
			prev, _ := utf8.DecodeLastRuneInString(line[:p])
			if p > 0 && isIDRune(prev) {
				break
			}
			q := p
			for q < len(line) {
				r, n := utf8.DecodeRuneInString(line[q:])
				if !isIDRune(r) {
					break
				}
				q += n
			}
			if start, end, ok := flowShape(line, q); ok {
				d.code(line[done:start])
				flowLabel(line[start:end], d)
				done, p = end, end
				continue
			}
			p = q
			continue
		}
		p += size
	}
	d.code(line[done:])
}

// flowShape finds the label of a node shape opening at line[at:].
func flowShape(line string, at int) (start, end int, ok bool) {
	for _, s := range flowShapes {
		if !strings.HasPrefix(line[at:], s.open) {
			continue
		}
		start = at + len(s.open)
		from := start
		if strings.HasPrefix(line[start:], `"`) {
			q := strings.IndexByte(line[start+1:], '"')
			if q < 0 {
				return 0, 0, false
			}
			from = start + 1 + q + 1
		}
		end = -1
		for _, c := range s.closes {
			if i := strings.Index(line[from:], c); i >= 0 && (end < 0 || from+i < end) {
				end = from + i
			}
		}
		return start, end, end >= 0
	}
	return 0, 0, false
}

// flowLabel adds a node or edge label, quoted or not.
func flowLabel(s string, d *diagramBuilder) {
	trimmed := strings.TrimSpace(s)
	lead := s[:strings.Index(s, trimmed)]
	trail := s[len(lead)+len(trimmed):]
	d.code(lead)
	if len(trimmed) >= 2 && strings.HasPrefix(trimmed, `"`) && strings.HasSuffix(trimmed, `"`) {
		d.code(`"`)
		d.label(trimmed[1:len(trimmed)-1], escapeQuoted)
		d.code(`"`)
	} else {
		d.label(trimmed, escapeFlowLabel)
	}
	d.code(trail)
}

func escapeQuoted(s string) string { return strings.ReplaceAll(s, `"`, "#quot;") }

// escapeFlowLabel quotes a label that has characters of the syntax.
func escapeFlowLabel(s string) string {
	if strings.ContainsAny(s, `[](){}|<>"`) {
		return `"` + escapeQuoted(s) + `"`
	}
	return s
}

// escapeFlowTitle writes a subgraph title given without brackets.
func escapeFlowTitle(s string) string {
	if strings.ContainsAny(s, `[](){}|<>"`) {
		return `" ` + escapeQuoted(s) + `"`
	}
	return s
}

// Sequence diagrams.

var (
	seqAlias   = regexp.MustCompile(`^(\s*(?:participant|actor)\s+\S+\s+as\s+)(.*?)(\s*)$`)
	seqBlock   = regexp.MustCompile(`^(\s*(?:loop|alt|else|opt|par|and|critical|option|break)\s+)(.*?)(\s*)$`)
	seqNote    = regexp.MustCompile(`(?i)^(\s*note\s+(?:left of|right of|over)\s+[^:]+:\s*)(.*?)(\s*)$`)
	seqMessage = regexp.MustCompile(`^(\s*[^:%]+?(?:-{1,2}(?:>>|>|x|\)))[+-]?[^:]*:\s*)(.*?)(\s*)$`)
	seqTitle   = regexp.MustCompile(`^(\s*title:?\s+)(.*?)(\s*)$`)
)

func escapeSequence(s string) string { return strings.ReplaceAll(s, ";", "#59;") }

func parseSequenceLine(line string, d *diagramBuilder) {
	for _, re := range []*regexp.Regexp{seqAlias, seqBlock, seqNote, seqMessage, seqTitle} {
		if m := re.FindStringSubmatch(line); m != nil {
			d.labelLine(m, escapeSequence)
			return
		}
	}
	d.code(line)
}

// Pie charts.

var (
	pieTitle = regexp.MustCompile(`^(\s*(?:pie(?:\s+showData)?\s+)?title\s+)(.*?)(\s*)$`)
	pieSlice = regexp.MustCompile(`^(\s*")([^"]*)("\s*:.*)$`)
)

func parsePieLine(line string, d *diagramBuilder) {
	if m := pieTitle.FindStringSubmatch(line); m != nil {
		d.labelLine(m, escapeSequence)
	} else if m := pieSlice.FindStringSubmatch(line); m != nil {
		d.labelLine(m, escapeQuoted)
	} else {
		d.code(line)
	}
}

// State diagrams.

var (
	stateCode   = regexp.MustCompile(`^\s*(%%|classDef\s|class\s|style\s|direction\s|\[\*\]\s*$|[}{]\s*$|end note)`)
	stateQuoted = regexp.MustCompile(`^(\s*state\s+")([^"]*)(".*)$`)
	stateNote   = regexp.MustCompile(`^(\s*note\s+(?:left|right)\s+of\s+\S+\s*:\s*)(.*?)(\s*)$`)
	// stateColon is a state's description or a transition's label.
	stateColon = regexp.MustCompile(`^(\s*[^:%"]+?\s*:\s*)(.*?)(\s*)$`)
)

func parseStateLine(line string, d *diagramBuilder) {
	if stateCode.MatchString(line) {
		d.code(line)
		return
	}
	for _, re := range []*regexp.Regexp{stateQuoted, stateNote, stateColon} {
		if m := re.FindStringSubmatch(line); m != nil {
			if re == stateQuoted {
				d.labelLine(m, escapeQuoted)
			} else {
				d.labelLine(m, escapeSequence)
			}
			return
		}
	}
	d.code(line)
}

// Gantt charts and journeys.

var (
	taskCode    = regexp.MustCompile(`^\s*(%%|dateFormat\s|axisFormat\s|tickInterval\s|excludes\s|includes\s|todayMarker\s|weekday\s|weekend\s|inclusiveEndDates|topAxis|accTitle|accDescr|click\s)`)
	taskHeading = regexp.MustCompile(`^(\s*(?:title|section)\s+)(.*?)(\s*)$`)
	// taskName is the name of a task, before the colon of its data.
	taskName = regexp.MustCompile(`^(\s*)([^:%]*?)(\s*:.*)$`)
)

// escapeTask keeps a task's name off its colon, which starts its data.
func escapeTask(s string) string {
	return strings.NewReplacer(":", "：", "#", "＃", ";", "；").Replace(s)
}

func parseTaskLine(line string, d *diagramBuilder) {
	switch {
	case taskCode.MatchString(line):
		d.code(line)
	case taskHeading.MatchString(line):
		d.labelLine(taskHeading.FindStringSubmatch(line), escapeTask)
	case taskName.MatchString(line):
		d.labelLine(taskName.FindStringSubmatch(line), escapeTask)
	default:
		d.code(line)
	}
}
