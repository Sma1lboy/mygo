package ui

import "github.com/egoist/mygo/internal/platform"

// caretHost is a host whose system may blink the caret by itself.
type caretHost interface {
	systemCaret() platform.CaretSurface
}

// syncCaret, after each frame, has the system blink the caret from when
// it first blinks off, where the system can (platform.CaretSurface), and
// takes the caret back into the frames as soon as something of it
// changes. The input always paints the caret itself after a key or a
// move, so nothing of the system's has to follow the frames: it only
// stands still, in a window that may then draw none.
func (e *engine) syncCaret() {
	b := &e.blink
	if !b.system && (b.id == 0 || b.on || b.cancel == nil) {
		return
	}
	h, ok := e.host.(caretHost)
	if !ok {
		return
	}
	s := h.systemCaret()
	if s == nil {
		return
	}
	// The caret blinks, is off now and stands where nothing covers it.
	alive := b.id != 0 && b.id == e.focused && !e.unfocused && !b.on
	fits := alive && b.box.W > 0 && b.box.H > 0 && e.sentInput.Active && e.showsAt(b.id, b.box)
	now := toldCaret{e.toWindow(rectF(b.box)), b.color, e.sentInput.Caret}
	if b.system {
		if fits && now == b.told {
			return
		}
		b.system = false
		s.HideCaret()
		if alive {
			e.restartBlink(b.id)
		}
		return
	}
	if !fits || e.moves() || b.frame != int(e.stats.Frames) {
		return
	}
	b.cancel()
	b.cancel = nil
	b.system, b.told = true, now
	s.ShowCaret(now.box, platform.Color(sceneColor(b.color)), blinkInterval, blinkFor-e.clock().Sub(b.since))
}

// showsAt reports whether the pointer finds id, or what is in it, at the
// middle of r: nothing that takes clicks covers it there.
func (e *engine) showsAt(id nodeID, r Rect) bool {
	h := e.hit(Point{r.X + r.W/2, r.Y + r.H/2})
	return h != 0 && e.within(h, id)
}
