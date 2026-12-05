package app

import (
	"testing"

	"github.com/egoist/mygo"
)

func TestThePanelShowsByTheCursorWithinTheWorkArea(t *testing.T) {
	// A display of 1440×900 with the menu bar above its work area, and one
	// to its left.
	main := mygo.Rectangle{X: 0, Y: 25, Width: 1440, Height: 875}
	left := mygo.Rectangle{X: -1920, Y: 0, Width: 1920, Height: 1080}
	const w, h = 460, 320
	for _, tc := range []struct {
		name   string
		cursor mygo.Point
		area   mygo.Rectangle
		want   mygo.Point
	}{
		{"below the cursor", mygo.Point{X: 300, Y: 200}, main, mygo.Point{X: 300, Y: 200 + cursorGap}},
		{"below the cursor, just fitting", mygo.Point{X: 300, Y: 900 - h - cursorGap}, main, mygo.Point{X: 300, Y: 900 - h}},
		{"above the cursor near the bottom", mygo.Point{X: 300, Y: 800}, main, mygo.Point{X: 300, Y: 800 - cursorGap - h}},
		{"above the Dock with the cursor on it", mygo.Point{X: 300, Y: 890}, mygo.Rectangle{X: 0, Y: 25, Width: 1440, Height: 805}, mygo.Point{X: 300, Y: 830 - h}},
		{"inside the right edge", mygo.Point{X: 1300, Y: 200}, main, mygo.Point{X: 1440 - w, Y: 200 + cursorGap}},
		{"below the menu bar", mygo.Point{X: 300, Y: 0}, main, mygo.Point{X: 300, Y: 25}},
		{"on a display left of the main one", mygo.Point{X: -100, Y: 100}, left, mygo.Point{X: -w, Y: 100 + cursorGap}},
		{"at the top of an area too short for either side", mygo.Point{X: 0, Y: 200}, mygo.Rectangle{Width: 800, Height: 400}, mygo.Point{X: 0, Y: 0}},
	} {
		got := panelOrigin(tc.cursor, w, h, tc.area)
		if got != tc.want {
			t.Errorf("%s: the panel is at %v, want %v", tc.name, got, tc.want)
		}
		if got.X < tc.area.X || got.Y < tc.area.Y || got.X+w > tc.area.X+tc.area.Width || got.Y+h > tc.area.Y+tc.area.Height {
			t.Errorf("%s: the panel at %v is not within %v", tc.name, got, tc.area)
		}
	}
}

func TestThePanelShowsATranslationTheMainWindowFinished(t *testing.T) {
	s := testSession(t)
	s.main.input = "The quick brown fox."
	r := startRun(s)
	s.main.addPiece(r, "素早い茶色の狐。")
	s.main.finish(r, "pfnet/plamo-3-translate", nil)

	q := s.quick.tr
	q.input = "The quick brown fox."
	q.translate()
	if q.running != nil || q.output != "素早い茶色の狐。" || !q.cached {
		t.Errorf("the panel shows %q, running %v, cached %v", q.output, q.running != nil, q.cached)
	}
}
