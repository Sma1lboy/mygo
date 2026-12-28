package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// thread is a selectable column of texts a test adds to and takes from.
func thread(lines *Signal[[]string]) (*Tester, *Element) {
	doc := new(Element)
	tt := NewTester(func() {
		*doc = Column().Selectable().Style(style.Width(300)).Children(func() {
			For(lines.Get, func(s string) string { return s }, func(s string) {
				Box().Children(func() { Text(s) })
			})
		})
	}, 400, 300)
	return tt, doc
}

func TestSelectionKeepsWhatStaysBetweenItsEnds(t *testing.T) {
	lines := NewSignalFunc([]string{"one", "today", "two"}, nil)
	tt, _ := thread(lines)
	selectBetween(t, tt, "one", 1, "two", 2)
	lines.Set([]string{"one", "two"})
	tt.Frame()
	tt.Frame()
	if got := copied(tt); got != "ne\ntw" {
		t.Fatalf("a text between removed: %q", got)
	}
	lines.Set([]string{"one", "today", "two"})
	tt.Frame()
	tt.Frame()
	if got := copied(tt); got != "ne\ntoday\ntw" {
		t.Fatalf("and put back: %q", got)
	}
}

func TestSelectionGoesWithAnEnd(t *testing.T) {
	lines := NewSignalFunc([]string{"one", "two"}, nil)
	tt, doc := thread(lines)
	selectBetween(t, tt, "one", 1, "two", 2)
	lines.Set([]string{"one"})
	tt.Frame()
	tt.Frame()
	if _, _, ok := doc.SelectionEnds(); ok {
		t.Fatalf("still selected: %q", copied(tt))
	}
}

func TestSelectionDragGoesOnAsTextIsPutAbove(t *testing.T) {
	lines := NewSignalFunc([]string{"one", "two", "three"}, nil)
	tt, _ := thread(lines)
	tt.Press(textAt(t, tt, "three", 3), 0)
	tt.MoveTo(textAt(t, tt, "two", 1))
	lines.Set([]string{"zero", "one", "two", "three"})
	tt.Frame()
	tt.Frame()
	tt.MoveTo(textAt(t, tt, "zero", 2))
	tt.Release(textAt(t, tt, "zero", 2))
	if got := copied(tt); got != "ro\none\ntwo\nthr" {
		t.Fatalf("copied %q", got)
	}
}
