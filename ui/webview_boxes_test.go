package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// A plain box over a web view leaves the pointer to the page, unless the
// content said its boxes take it; one that passes it through never does.
func TestBoxesTakePointerOverWebView(t *testing.T) {
	for _, take := range []bool{false, true} {
		page := newTestWebView()
		tt := NewTester(func() {
			if take {
				Current().BoxesTakePointer()
			}
			over := func(x float32) Element {
				return Box().Style(style.Position(style.Absolute), style.Left(x), style.Top(50), style.Width(40), style.Height(40))
			}
			Box().Style(fill).Children(func() {
				WebView(page).Style(fill)
				over(50)
				over(150).PassThrough(true)
			})
		}, 400, 300)
		if got := webViewAt(tt, Point{60, 60}) == nil; got != take {
			t.Errorf("boxes take the pointer %v: the box over the page takes it %v", take, got)
		}
		if webViewAt(tt, Point{160, 60}) != page.n || webViewAt(tt, Point{300, 200}) != page.n {
			t.Errorf("boxes take the pointer %v: the page does not have it beside the box", take)
		}
	}
}
