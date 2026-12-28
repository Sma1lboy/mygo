package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

func TestSelectionPoints(t *testing.T) {
	var doc, one, two, rich Element
	tt := NewTester(func() {
		doc = Column().Selectable().Style(style.Width(300)).Children(func() {
			one = Text("First paragraph.")
			two = Text("Second paragraph.")
			rich = RichText(func() {
				Text("ab")
				Box().Style(style.Width(20), style.Height(20))
				Text("cd")
			})
		})
	}, 400, 200)
	selectBetween(t, tt, "Second paragraph.", 6, "First paragraph.", 5)
	a, b, ok := doc.SelectionEnds()
	if !ok || a.Element != two || a.At != 6 || b.Element != one || b.At != 5 {
		t.Fatalf("a drag upwards: %v %v %v", a, b, ok)
	}
	doc.SelectTexts(TextPoint{one, 0}, TextPoint{one, 5})
	tt.Frame()
	if got := copied(tt); got != "First" {
		t.Fatalf("copied %q", got)
	}
	r := one.TextRects(0, 5)
	if len(r) != 1 || r[0].W <= 0 || r[0].H <= 0 || r[0].X != 0 {
		t.Fatalf("rectangles of one line: %v", r)
	}
	if next := one.TextRects(5, 6); next[0].X != r[0].X+r[0].W {
		t.Fatalf("%v does not follow %v", next, r)
	}
	doc.SelectTexts(TextPoint{one, 0}, TextPoint{rich, 99})
	tt.Frame()
	for _, p := range doc.SelectedTexts() {
		t.Logf("%q %d-%d", p.Text, p.Start, p.End)
	}
	doc.SelectTexts(TextPoint{}, TextPoint{})
	if _, _, ok := doc.SelectionEnds(); ok {
		t.Fatal("still selected")
	}
}
