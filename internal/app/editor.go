package app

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

// Attach returns what the page should show, when it (re)loads. The page
// numbers what it types from 1 again.
func (e Editor) Attach() Snapshot {
	var snap Snapshot
	mygo.RunOnMain(func() {
		e.s.typedSeq = 0
		snap = Snapshot{Input: e.s.main.input, Output: e.s.output()}
	})
	return snap
}

// Input tells the text the user typed, numbered in the order typed: each
// call runs on a goroutine of its own, so they may arrive out of order.
func (e Editor) Input(seq int, text string) {
	mygo.RunOnMain(func() { e.s.typed(seq, text) })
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
