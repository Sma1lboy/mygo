//go:build darwin && !ios

package darwin

import (
	"sync"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/egoist/mygo/internal/platform"
)

// The caret of a window with nothing else to draw is a layer of Core
// Animation over the GPU renderer's: the window server blinks it, and the
// app draws no frames for it, so the Metal driver gives its memory back.

var (
	caretOnce     sync.Once
	msgColorSRGB  func(cls id, sel objc.SEL, r, g, b, a float64) id
	msgSetFloat64 func(obj id, sel objc.SEL, v float64)
	msgSetFloat32 func(obj id, sel objc.SEL, v float32)
)

func loadCaret() {
	caretOnce.Do(func() {
		purego.RegisterFunc(&msgColorSRGB, msgSendAddr)
		purego.RegisterFunc(&msgSetFloat64, msgSendAddr)
		purego.RegisterFunc(&msgSetFloat32, msgSendAddr)
	})
}

// ShowCaret implements platform.CaretSurface.
func (s *surface) ShowCaret(r platform.RectF, c platform.Color, interval, during time.Duration) {
	loadCaret()
	tx := class("CATransaction")
	send(tx, "begin")
	defer send(tx, "commit")
	send(tx, "setDisableActions:", 1)
	if s.caret == 0 {
		s.caret = send(send(class("CALayer"), "alloc"), "init")
		msgSetFloat64(s.caret, sel("setZPosition:"), 1)
		send(send(s.view, "layer"), "addSublayer:", uintptr(s.caret))
	}
	l := s.caret
	msgSetRect(l, sel("setFrame:"), NSRect{NSPoint{r.X, r.Y}, NSSize{r.W, r.H}})
	color := msgColorSRGB(class("NSColor"), sel("colorWithSRGBRed:green:blue:alpha:"),
		float64(c.R)/255, float64(c.G)/255, float64(c.B)/255, float64(c.A)/255)
	send(l, "setBackgroundColor:", uintptr(send(color, "CGColor")))
	send(l, "setHidden:", 0)
	send(l, "removeAllAnimations")
	// Off and on in turns, starting off; it ends shown, as the layer is.
	turns := float32(max(during/(2*interval), 0))
	if turns == 0 {
		return
	}
	num := func(v float64) id { return msgFloatID(class("NSNumber"), sel("numberWithDouble:"), v) }
	a := send(class("CAKeyframeAnimation"), "animationWithKeyPath:", uintptr(nsString("opacity")))
	send(a, "setValues:", uintptr(nsArray(num(0), num(1))))
	send(a, "setKeyTimes:", uintptr(nsArray(num(0), num(0.5), num(1))))
	send(a, "setCalculationMode:", uintptr(nsString("discrete")))
	msgSetFloat64(a, sel("setDuration:"), (2 * interval).Seconds())
	msgSetFloat32(a, sel("setRepeatCount:"), turns)
	send(l, "addAnimation:forKey:", uintptr(a), uintptr(nsString("blink")))
}

// HideCaret implements platform.CaretSurface.
func (s *surface) HideCaret() {
	if s.caret == 0 {
		return
	}
	tx := class("CATransaction")
	send(tx, "begin")
	send(tx, "setDisableActions:", 1)
	send(s.caret, "removeAllAnimations")
	send(s.caret, "setHidden:", 1)
	send(tx, "commit")
}
