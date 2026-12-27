package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// An element observing input sees the pointer move over what is in it.
func TestObserveInputMoves(t *testing.T) {
	var got []Point
	tt := NewTester(func() {
		Box().Style(style.Width(200), style.Height(100)).ObserveMoves(func(ev InputEvent) {
			if ev.Kind == InputPointerMove {
				got = append(got, Point{ev.X, ev.Y})
			}
		}).Children(func() { Box().Style(style.Width(50), style.Height(50)).OnClick(func() {}) })
	}, 300, 100)
	tt.Frame()
	tt.MoveTo(Point{10, 20})
	tt.MoveTo(Point{120, 30})
	tt.MoveTo(Point{250, 30})
	if len(got) != 2 || got[0] != (Point{10, 20}) || got[1] != (Point{120, 30}) {
		t.Fatalf("saw %v", got)
	}
}
