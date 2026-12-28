//go:build darwin && !ios

package darwin

import (
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
)

func TestReleasedFrameWithPausedLink(t *testing.T) {
	load()
	if objc.GetClass("MyGoTestFrameWindow") == 0 {
		classDef("MyGoTestFrameWindow", "NSObject", nil, []objc.MethodDef{
			method("isVisible", func(id, objc.SEL) bool { return true }),
			method("occlusionState", func(id, objc.SEL) int { return 2 }),
			method("screen", func(id, objc.SEL) id { return 0 }),
			method("setPaused:", func(id, objc.SEL, bool) {}),
		})
	}
	for _, again := range []bool{false, true} {
		name := "available"
		if again {
			name = "held again"
		}
		t.Run(name, func(t *testing.T) {
			win := send(class("MyGoTestFrameWindow"), "new")
			defer release(win)
			h := &frameHandler{wait: true}
			b := &Backend{bySurface: map[id]*surface{}}
			s := &surface{w: &window{h: h, b: b, win: win}, view: win, link: win, drawn: true}
			b.bySurface[s.view] = s
			held := true
			s.HoldFrames(func() bool { return held })
			s.RequestFrame()
			held = false
			s.ReleaseFrames()
			drainMainQueue()
			if s.linkRunning || !s.deferred || len(h.paced) != 1 || !h.paced[0] {
				t.Fatalf("busy: link running %v, deferred %v, frames %v", s.linkRunning, s.deferred, h.paced)
			}
			held = again
			h.wait = false
			b.post(s.FrameNow)
			drainMainQueue()
			if again {
				if len(h.paced) != 1 || s.heldAt.IsZero() || s.deferred {
					t.Fatalf("drawable arrived during a new hold: frames %v, held %v, deferred %v", h.paced, !s.heldAt.IsZero(), s.deferred)
				}
				s.lastFrame = time.Now().Add(-time.Second)
				held = false
				s.ReleaseFrames()
				drainMainQueue()
			}
			if len(h.paced) != 2 || h.paced[1] != again || s.deferred || s.due || !s.heldAt.IsZero() {
				t.Fatalf("released: frames %v, deferred %v, due %v, held %v", h.paced, s.deferred, s.due, !s.heldAt.IsZero())
			}
			s.ReleaseFrames()
			drainMainQueue()
			if len(h.paced) != 2 {
				t.Fatalf("extra frame: %v", h.paced)
			}
		})
	}
}
