package ui

// TextPoint is a place in the text of a paragraph: rune At of Element's.
type TextPoint struct {
	Element Element
	At      int
}

// SelectionEnds returns where the selection of a Selectable container was
// started and where it was taken to, which may stand before it, and
// whether it holds anything. It tracks the selection, as SelectedTexts
// does.
func (el Element) SelectionEnds() (anchor, caret TextPoint, ok bool) {
	sc := el.selection()
	if sc == nil {
		return TextPoint{}, TextPoint{}, false
	}
	sc.read()
	if _, _, ok := sc.bounds(); !ok {
		return TextPoint{}, TextPoint{}, false
	}
	at := func(p textPoint) TextPoint {
		return TextPoint{Element{c: sc.el.c, id: p.id, gen: sc.e.n(p.id).gen}, min(p.at, sc.runes(p.id))}
	}
	return at(sc.anchor), at(sc.caret), true
}

// SelectTexts selects the texts of a Selectable container between two
// places of them and gives the container the focus, which shows it. Two
// zero TextPoints drop the selection.
func (el Element) SelectTexts(anchor, caret TextPoint) {
	sc := el.selection()
	if sc == nil {
		return
	}
	a, b := textPoint{anchor.Element.node(), anchor.At}, textPoint{caret.Element.node(), caret.At}
	if a.id == 0 || b.id == 0 || sc.index(a.id) < 0 || sc.index(b.id) < 0 {
		a, b = textPoint{}, textPoint{}
	}
	if a == sc.anchor && b == sc.caret {
		return
	}
	sc.anchor, sc.caret, sc.dragging, sc.finger = a, b, false, false
	if a != b {
		sc.el.Focus()
	}
	sc.sync()
}

// TextRects returns the rectangles, in the window, that runes start to
// end of a paragraph show in, one or more for each line.
func (el Element) TextRects(start, end int) []Rect {
	id := el.node()
	if id == 0 || el.c.e.n(id).kind != kindText || start >= end {
		return nil
	}
	e := el.c.e
	r := e.absRect(id)
	l, t, rr, _ := e.style(id).edges()
	var out []Rect
	for _, s := range e.shape(id, max(r.W-l-rr, 0)).Selection(start, end) {
		out = append(out, e.posedRect(id, Rect{r.X + l + s.X, r.Y + t + s.Y, s.W, s.H}))
	}
	return out
}

func (el Element) selection() *selScope {
	id := el.node()
	if id == 0 {
		return nil
	}
	sc := el.c.e.ext[id].scoped()
	if sc == nil || sc.off {
		return nil
	}
	return sc
}
