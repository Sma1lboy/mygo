package ui

import "testing"

// What is typed while a click is still being handled reaches the input the
// click moved the focus to, in order, and not the one it left.
func TestHoldInput(t *testing.T) {
	a, b, busy := NewSignal(""), NewSignal(""), false
	var c *Context
	var second Element
	tt := NewTester(func() {
		c = Current()
		c.HoldInput(func() bool { return busy })
		TextInput(a).AutoFocus()
		second = TextInput(b).Element
	}, 300, 100)
	tt.Frame()
	tt.Type("x")
	busy = true
	tt.Type("hi")
	if a.Peek() != "x" || b.Peek() != "" {
		t.Fatalf("typed while busy: %q %q", a.Peek(), b.Peek())
	}
	second.Focus()
	busy = false
	c.ReleaseInput()
	tt.Frame()
	if a.Peek() != "x" || b.Peek() != "hi" {
		t.Fatalf("after: %q %q", a.Peek(), b.Peek())
	}
	tt.Type("!")
	if b.Peek() != "hi!" {
		t.Fatalf("then: %q", b.Peek())
	}
}

// A key a handler takes drops the text the system made of that key, not what
// an input method composes after it.
func TestHoldInputComposition(t *testing.T) {
	a, busy := NewSignal(""), false
	var c *Context
	tt := NewTester(func() {
		c = Current()
		c.HoldInput(func() bool { return busy })
		TextInput(a).AutoFocus()
	}, 300, 100)
	tt.Frame()
	tt.Type("x")
	busy = true
	tt.Key(0, KeyLeft)
	tt.Compose("zhong", 5)
	tt.Type("中")
	busy = false
	c.ReleaseInput()
	tt.Frame()
	if a.Peek() != "中x" {
		t.Fatalf("composed while busy: %q", a.Peek())
	}
}
