//go:build darwin && !ios

package darwin

import (
	"testing"
	"time"

	"github.com/egoist/mygo/internal/platform"
)

// frameHandler is a window handler that leaves the paced frames it is
// sent to draw later while wait is true.
type frameHandler struct {
	platform.WindowHandler
	wait  bool
	paced []bool
}

func (h *frameHandler) SurfaceEvent(ev platform.SurfaceEvent) bool {
	if ev.Kind != platform.SurfaceFrame {
		return false
	}
	h.paced = append(h.paced, ev.Paced)
	return ev.Paced && h.wait
}

// TestDeferredFrames checks that the display link keeps running while the
// content leaves a paced frame to draw later, and only then: once FrameNow
// draws it, and once the content draws any other frame instead (as a
// resize's, or a paced one it can draw), which draws what the one left
// would have, as the content then never calls FrameNow for it.
func TestDeferredFrames(t *testing.T) {
	h := &frameHandler{}
	s := &surface{w: &window{h: h}}
	h.wait = true
	s.frameNow(true)
	if !s.deferred {
		t.Fatal("a paced frame left to draw later: not deferred")
	}
	h.wait = false
	s.FrameNow()
	if s.deferred || h.paced[len(h.paced)-1] {
		t.Fatalf("drawn at once: deferred %v, sent paced %v", s.deferred, h.paced[len(h.paced)-1])
	}

	// A frame AppKit displays, not paced, draws the one left.
	h.wait = true
	s.frameNow(true)
	s.frameNow(false)
	if s.deferred {
		t.Fatal("a frame drawn meanwhile left the link running")
	}

	// A paced frame the content draws, as after its renderer was let go.
	s.frameNow(true)
	h.wait = false
	s.frameNow(true)
	if s.deferred {
		t.Fatal("a paced frame drawn left the link running")
	}

	// Refreshes passing while the content waits keep it deferred.
	h.wait = true
	s.frameNow(true)
	s.frameNow(true)
	if !s.deferred {
		t.Fatal("refreshes passing while the content waits: not deferred")
	}
}

// TestDrawSoon checks that a frame asked for after a pause draws from the
// backend's queue, outside AppKit's display of views (#883), once however
// often it is asked for meanwhile, and not at all when another drew
// first, as a resize's does when AppKit displays the view, unless it was
// asked for again after that one.
func TestDrawSoon(t *testing.T) {
	h := &frameHandler{}
	b := &Backend{bySurface: map[id]*surface{}}
	s := &surface{w: &window{b: b, h: h}, view: 1}
	b.bySurface[s.view] = s
	s.drawSoon()
	s.drawSoon()
	if len(h.paced) != 0 {
		t.Fatal("drew at once")
	}
	drainMainQueue()
	if len(h.paced) != 1 || h.paced[0] {
		t.Fatalf("frames drawn from the queue: %v, want one not paced", h.paced)
	}

	s.drawSoon()
	s.frameNow(false)
	drainMainQueue()
	if len(h.paced) != 2 {
		t.Fatalf("drew %d frames, want the one drawn meanwhile alone", len(h.paced)-1)
	}

	// One asked for after the frame drawn meanwhile, as once the window
	// whose first frame AppKit drew while the window was out of sight
	// shows (SurfaceShown), still draws: dropped with the first, what
	// moves would stop for good.
	s.drawSoon()
	s.frameNow(false)
	s.drawSoon()
	drainMainQueue()
	if len(h.paced) != 4 || s.soon {
		t.Fatalf("asked for after the frame drawn meanwhile: drew %d frames from the queue, want 1", len(h.paced)-3)
	}

	// A window closed meanwhile draws none.
	s.drawSoon()
	s.w.closed = true
	drainMainQueue()
	if len(h.paced) != 4 || s.soon {
		t.Fatalf("a closed window drew %d frames (soon %v)", len(h.paced)-4, s.soon)
	}
}

// TestHoldFrames checks that a frame held does not count as drawn, comes once
// let go, and is not put off for good by holds that follow each other.
func TestHoldFrames(t *testing.T) {
	h := &frameHandler{}
	b := &Backend{bySurface: map[id]*surface{}}
	s := &surface{w: &window{b: b, h: h}, view: 1}
	b.bySurface[s.view] = s
	held := false
	s.HoldFrames(func() bool { return held })
	s.drawSoon() // asked for before the hold
	held = true
	drainMainQueue()
	if len(h.paced) != 0 || !s.lastFrame.IsZero() || s.heldAt.IsZero() {
		t.Fatalf("held: drew %d, counted as drawn %v, put off %v", len(h.paced), !s.lastFrame.IsZero(), !s.heldAt.IsZero())
	}
	held = false
	s.drawSoon()
	drainMainQueue()
	if len(h.paced) != 1 || !h.paced[0] || !s.heldAt.IsZero() {
		t.Fatalf("let go: drew %d", len(h.paced))
	}
	held = true
	if !s.putOff() {
		t.Fatal("not held")
	}
	s.heldAt = s.heldAt.Add(-holdMax)
	if s.putOff() {
		t.Fatal("held for longer than holdMax")
	}
}

// TestOverdue checks which frames put off draw as soon as they are let go of:
// those whose refresh passed meanwhile, never two in one refresh, nor one still
// held.
func TestOverdue(t *testing.T) {
	s := &surface{w: &window{h: &frameHandler{}}}
	held := true
	s.HoldFrames(func() bool { return held })
	const refresh = time.Second / 120
	now := time.Now()
	s.lastFrame = now.Add(-refresh)
	if s.overdue(now, refresh) {
		t.Fatal("overdue though none was put off")
	}
	s.heldAt = now
	if s.overdue(now, refresh) {
		t.Fatal("overdue though still held")
	}
	held = false
	if !s.overdue(now, refresh) {
		t.Fatal("let go of a refresh after the last frame: not overdue")
	}
	s.lastFrame = now.Add(-refresh / 2)
	if s.overdue(now, refresh) {
		t.Fatal("overdue within a refresh of the last frame")
	}
	s.frameNow(true)
	s.lastFrame = now.Add(-refresh)
	if s.overdue(now, refresh) {
		t.Fatal("overdue though drawn since")
	}
}
