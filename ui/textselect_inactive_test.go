package ui

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
)

func TestSelectionStaysGreyWithoutTheKeyboard(t *testing.T) {
	var doc, one Element
	tt := NewTester(func() {
		doc = Column().Selectable().Style(style.Width(300)).Children(func() {
			one = Text("First paragraph.")
		})
	}, 400, 200)
	doc.SelectTexts(TextPoint{one, 0}, TextPoint{one, 5})
	tt.Frame()
	r := one.TextRects(0, 5)[0]
	// The top left corner of the highlight, clear of any glyph.
	at := func() color.RGBA { return tt.Image().RGBAAt(int(r.X), int(r.Y)) }
	focused := at()
	grey := color.RGBA{0xdc, 0xdc, 0xdc, 0xff}
	if focused == grey {
		t.Fatalf("grey with the keyboard")
	}
	tt.e.event(platform.SurfaceEvent{Kind: platform.SurfaceBlur})
	tt.Frame()
	if got := at(); got != grey {
		t.Fatalf("without the keyboard %v, not grey", got)
	}
	tt.e.event(platform.SurfaceEvent{Kind: platform.SurfaceFocus})
	tt.Frame()
	if got := at(); got != focused {
		t.Fatalf("with the keyboard again %v, not %v", got, focused)
	}
}
