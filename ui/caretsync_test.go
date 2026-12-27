package ui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
)

// fakeCaret is a system's caret that keeps where it was shown.
type fakeCaret struct {
	at     platform.RectF
	shown  bool
	during time.Duration
	shows  int
}

func (c *fakeCaret) ShowCaret(r platform.RectF, _ platform.Color, _, during time.Duration) {
	c.at, c.shown, c.during, c.shows = r, true, during, c.shows+1
}
func (c *fakeCaret) HideCaret() { c.shown = false }

// The system blinks the caret of an input left alone, and the window draws
// no frames for it; a key takes it back into the frames at once.
func TestSystemCaretTakesOver(t *testing.T) {
	v, caret := NewSignal("hello"), &fakeCaret{}
	tt := NewTester(func() { TextInput(v).Label("input").Style(style.Width(200), style.Height(40)).AutoFocus() }, 300, 100)
	tt.h.caret = caret
	tt.Frame()
	id := tt.find("input")
	if caret.shown || !tt.e.caretShown(id) {
		t.Fatal("the frames do not draw the caret at first")
	}
	tt.Advance(blinkInterval)
	if !caret.shown || tt.e.caretShown(id) {
		t.Fatalf("shown by the system %v, by the frames %v, after a blink", caret.shown, tt.e.caretShown(id))
	}
	if in := tt.h.input.Caret; caret.at.X < in.X-1 || caret.at.X > in.X+1 || caret.at.Y != in.Y || caret.at.H != in.H {
		t.Fatalf("the system's caret is at %v, the input method's at %v", caret.at, in)
	}
	if caret.during <= 0 || caret.during >= blinkFor {
		t.Fatalf("it blinks for %v", caret.during)
	}
	frames := tt.e.stats.Frames
	tt.Advance(10 * time.Second)
	if n := tt.e.stats.Frames - frames; n != 0 {
		t.Fatalf("%d frames drawn while the system blinks the caret", n)
	}
	was := caret.at
	tt.Type("x")
	tt.Frame()
	if caret.shown || !tt.e.caretShown(id) {
		t.Fatal("a key does not bring the caret back into the frames")
	}
	tt.Advance(blinkInterval)
	if !caret.shown || caret.at.X <= was.X {
		t.Fatalf("after a key, shown %v at %v, before at %v", caret.shown, caret.at, was)
	}
	tt.e.event(platform.SurfaceEvent{Kind: platform.SurfaceBlur})
	tt.Frame()
	if caret.shown {
		t.Fatal("it shows in a window without the keyboard")
	}
}

// It moves with what scrolls the input, is cut where the input is, and
// goes where something covers it.
func TestSystemCaretFollowsTheInput(t *testing.T) {
	v, caret, covered := NewSignal("hello"), &fakeCaret{}, NewSignal(false)
	var list Element
	tt := NewTester(func() {
		list = ScrollView().Style(style.Width(300), style.Height(100)).Children(func() {
			Box().Style(style.Height(40), style.Shrink(0))
			TextInput(v).Label("input").Style(style.Width(200), style.Height(40), style.Shrink(0)).AutoFocus()
			Box().Style(style.Height(400), style.Shrink(0))
		})
		Show(covered.Get, func() {
			Box().Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Width(300), style.Height(100), style.Background(style.RGB(0, 0, 0))).OnClick(func() {})
		})
	}, 300, 100)
	tt.h.caret = caret
	tt.Frame()
	tt.Advance(blinkInterval)
	was := caret.at
	if !caret.shown {
		t.Fatal("the system does not blink the caret")
	}
	tt.e.handle(func() { list.ScrollTo(0, 20) })
	tt.Frame()
	if caret.shown {
		t.Fatal("it stands still while the input scrolls")
	}
	tt.Advance(blinkInterval)
	if !caret.shown || caret.at.Y != was.Y-20 {
		t.Fatalf("scrolled by 20, shown %v at %v, before at %v", caret.shown, caret.at, was)
	}
	tt.e.handle(func() { list.ScrollTo(0, 60) }) // the caret's top is out of view
	tt.Frame()
	tt.Advance(blinkInterval)
	if !caret.shown || caret.at.Y < 0 || caret.at.H >= was.H {
		t.Fatalf("cut by the view, shown %v at %v, before at %v", caret.shown, caret.at, was)
	}
	tt.e.handle(func() { list.ScrollTo(0, 0) })
	tt.Frame()
	tt.Advance(blinkInterval)
	covered.Set(true)
	tt.Frame()
	if caret.shown {
		t.Fatal("it shows over what covers the input")
	}
	tt.Advance(3 * blinkInterval)
	if caret.shown {
		t.Fatal("it comes back over what covers the input")
	}
}
