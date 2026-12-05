package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
)

// OutputChanged sends the page the translation to show.
var OutputChanged = mygo.NewEvent[Output]("outputChanged")

// InputReplaced sends the page text that replaces what the user typed, as
// after swapping the languages or clearing.
var InputReplaced = mygo.NewEvent[string]("inputReplaced")

// Editor is what the page of the text and its translation calls.
type Editor struct {
	s *session
}

// Snapshot is what the page shows as it loads.
type Snapshot struct {
	Input  string `json:"input"`
	Output Output `json:"output"`
}

// Attach returns what the page should show, when it (re)loads.
func (e Editor) Attach() Snapshot {
	var snap Snapshot
	mygo.RunOnMain(func() { snap = Snapshot{Input: e.s.input, Output: e.s.output()} })
	return snap
}

// Input tells the text the user typed.
func (e Editor) Input(text string) {
	mygo.RunOnMain(func() { e.s.setInput(text) })
}

// shortModel names a model briefly: "pfnet/plamo-3-translate-2b-GGUF:Q4_K_M"
// is "plamo-3-translate-2b".
func shortModel(id string) string {
	id = id[strings.LastIndex(id, "/")+1:]
	if i := strings.IndexByte(id, ':'); i >= 0 {
		id = id[:i]
	}
	if strings.HasSuffix(strings.ToLower(id), "-gguf") {
		id = id[:len(id)-len("-gguf")]
	}
	return id
}

func formatSeconds(d time.Duration) string {
	return fmt.Sprintf("%.1f 秒", d.Seconds())
}
