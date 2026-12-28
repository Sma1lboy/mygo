package ui

import "github.com/egoist/mygo/internal/platform"

// inputHold keeps input back while what came before is still being handled
// elsewhere (HoldInput).
type inputHold struct {
	busy      func() bool
	kept      []platform.SurfaceEvent
	replaying bool
	// dropText is set once a key replayed was taken by a handler: the text
	// the system made of it, told already as nobody had taken it, goes.
	dropText bool
}

// HoldInput keeps presses, keys and text back while busy reports true, in
// the order they came, until ReleaseInput: for content whose handlers run
// on another thread, as a script's, so that what is typed right after a
// click reaches what the click showed rather than what it replaced.
func (c *Context) HoldInput(busy func() bool) { c.e.hold = &inputHold{busy: busy} }

// ReleaseInput handles the input kept back, until busy reports true again.
func (c *Context) ReleaseInput() { c.e.releaseInput() }

func (e *engine) releaseInput() {
	h := e.hold
	if h == nil || h.replaying {
		return
	}
	if len(h.kept) == 0 || h.busy() || e.closed {
		return
	}
	if e.dirty() && !e.inFrame {
		// A press finds what the last frame placed: what came meanwhile is
		// laid out and painted first.
		e.frame(e.clock())
	}
	h.replaying = true
	defer func() { h.replaying = false }()
	for len(h.kept) > 0 && !h.busy() && !e.closed {
		ev := h.kept[0]
		h.kept = h.kept[1:]
		switch ev.Kind {
		case platform.KeyPressed:
			took := false
			ev.Handled = &took
			e.event(ev)
			h.dropText = took
			continue
		case platform.TextInput, platform.SurfaceCommand:
			if h.dropText {
				continue
			}
		case platform.PointerDown, platform.TextComposition, platform.KeyReleased:
			h.dropText = false
		}
		e.event(ev)
	}
	if len(h.kept) == 0 {
		h.kept, h.dropText = nil, false
	}
}

// keep reports whether ev waits.
func (h *inputHold) keep(e *engine, ev platform.SurfaceEvent) bool {
	if h == nil || h.replaying {
		return false
	}
	switch ev.Kind {
	case platform.PointerDown, platform.PointerUp, platform.PointerCancel, platform.KeyPressed, platform.KeyReleased,
		platform.RawKeyPressed, platform.TextInput, platform.TextComposition, platform.SurfaceCommand:
	case platform.PointerMove:
		if len(h.kept) == 0 {
			return false
		}
	default:
		return false
	}
	if !h.busy() {
		if len(h.kept) == 0 {
			return false
		}
		e.releaseInput()
		if len(h.kept) == 0 {
			return false
		}
	}
	h.kept = append(h.kept, ev)
	return true
}

// HoldFrames draws no frame while held reports true, for a refresh or two at
// most: for content another thread builds in steps, measuring between them,
// whose half-built states are not to show. held may be called at any time on
// the main thread; whoever lets go calls ReleaseFrames there. Only the
// surfaces that can (platform.HoldSurface) hold any.
func (c *Context) HoldFrames(held func() bool) {
	if s := c.holdSurface(); s != nil {
		s.HoldFrames(held)
	}
}

// ReleaseFrames asks for the frame HoldFrames put off, if any.
func (c *Context) ReleaseFrames() {
	if s := c.holdSurface(); s != nil {
		s.ReleaseFrames()
	}
}

func (c *Context) holdSurface() platform.HoldSurface {
	if h, ok := c.e.host.(*windowHost); ok && !h.detached {
		s, _ := h.conn.Surface.(platform.HoldSurface)
		return s
	}
	return nil
}
