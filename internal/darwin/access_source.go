//go:build darwin && !ios

package darwin

import (
	"slices"

	"github.com/ebitengine/purego/objc"

	"github.com/egoist/mygo/internal/platform"
)

// A surface with a source (platform.AccessSource) makes the element of a
// node as it is first asked for, not with every node of the content, and
// keeps it while the node is there. The view is then an element of its
// own, a group: AppKit would otherwise look inside it for the window's
// children, and a tool asking for those alone would have the content
// describe itself.

func (s *surface) SetAccessSource(src platform.AccessSource) {
	loadAccess()
	s.source = src
	withPool(func() { send(s.view, "setAccessibilityRole:", uintptr(nsString("AXGroup"))) })
}

// asked tells the source that something was asked for, not what AppKit
// asks as it is told news.
func (s *surface) asked() {
	if s.source != nil && !s.updating {
		s.source.Asked()
	}
}

// windowAccessMethods answer whether a window has the focus without its
// content being asked where the focus is, as AppKit does while the window is
// key: window managers ask every window.
func windowAccessMethods(class string) []objc.MethodDef {
	outside := func(self id, ask func() id) id {
		if w := theBackend.byNSWindow[self]; w != nil && w.surface != nil && w.surface.source != nil {
			w.surface.askedOutside = true
			defer func() { w.surface.askedOutside = false }()
		}
		return ask()
	}
	return []objc.MethodDef{
		method("isAccessibilityFocused", func(self id, cmd objc.SEL) bool {
			return byte(outside(self, func() id { return sendSuper(self, class, cmd) })) != 0
		}),
		method("accessibilityAttributeValue:", func(self id, cmd objc.SEL, attr id) id {
			if stringOf(attr) != "AXFocused" {
				return sendSuper(self, class, cmd, uintptr(attr))
			}
			return outside(self, func() id { return sendSuper(self, class, cmd, uintptr(attr)) })
		}),
	}
}

// quietly runs fn while setters called on elements are not taken for
// requests.
func (s *surface) quietly(fn func()) {
	was := s.updating
	s.updating = true
	fn()
	s.updating = was
}

// sourced returns the element of node nid, made with those around it if
// it is not yet, nil for a node that is gone.
func (s *surface) sourced(nid uint64) *accessElement {
	if nid == 0 || s.accessDead || s.w.closed {
		return nil
	}
	if el := s.elements[nid]; el != nil {
		return el
	}
	n, ok := s.source.Node(nid)
	if !ok {
		return nil
	}
	parent := s.view
	if up := s.source.Parent(nid); up != 0 {
		around := s.sourced(up)
		if around == nil {
			return nil
		}
		parent = around.obj
	}
	if s.elements == nil {
		s.elements = map[uint64]*accessElement{}
	}
	el := &accessElement{obj: send(send(class("MyGoAccessibilityElement"), "alloc"), "init"), s: s, parent: parent}
	s.elements[nid] = el
	s.w.b.byAccess[el.obj] = el
	s.quietly(func() {
		el.apply(n, true)
		send(el.obj, "setAccessibilityParent:", uintptr(parent))
	})
	return el
}

func (s *surface) sourcedAll(ids []uint64) []id {
	objs := make([]id, 0, len(ids))
	for _, nid := range ids {
		if el := s.sourced(nid); el != nil {
			objs = append(objs, el.obj)
		}
	}
	return objs
}

// fill gives an element those right inside it, as it is first asked for
// them.
func (s *surface) fill(el *accessElement) {
	if el.filled {
		return
	}
	el.filled = true
	s.quietly(func() {
		el.children = slices.Clone(s.source.Children(el.node.ID))
		send(el.obj, "setAccessibilityChildren:", uintptr(nsArray(s.sourcedAll(el.children)...)))
		if len(el.node.Controls) > 0 || el.linked != nil {
			el.linked = s.sourcedAll(el.node.Controls)
			send(el.obj, "setAccessibilityLinkedUIElements:", uintptr(nsArray(el.linked...)))
		}
		if r := el.node.Role; r == platform.RoleList || r == platform.RoleTree || r.Tabular() {
			s.fillRows(el)
		}
	})
}

// fillRows tells a list, a table or an outline its rows, those chosen,
// and its cells where they are.
func (s *surface) fillRows(el *accessElement) {
	var rows, chosen []id
	el.headers, el.chosen = nil, nil
	for _, rid := range el.children {
		row := s.sourced(rid)
		if row == nil || !rowRole(row.node.Role) {
			continue
		}
		s.fill(row)
		if el.headers == nil {
			for _, cid := range row.children {
				if c := s.elements[cid]; c != nil && c.node.Role == platform.RoleColumnHeader {
					el.headers = append(el.headers, cid)
				}
			}
			if el.headers != nil {
				s.placeCells(row, 0, nil)
				continue
			}
		}
		if row.node.PosInSet == 0 && row.node.RowIndex == 0 {
			send(row.obj, "setAccessibilityIndex:", uintptr(len(rows)))
		}
		rows = append(rows, row.obj)
		s.placeCells(row, len(rows), el.headers)
		if chooses(row.node) && row.node.States&platform.AccessChecked != 0 {
			chosen, el.chosen = append(chosen, row.obj), append(el.chosen, rid)
		}
	}
	el.count = max(el.node.SetSize, el.node.RowCount, len(rows))
	send(el.obj, "setAccessibilityRowCount:", uintptr(el.count))
	send(el.obj, "setAccessibilityRows:", uintptr(nsArray(rows...)))
	send(el.obj, "setAccessibilityVisibleRows:", uintptr(nsArray(rows...)))
	send(el.obj, "setAccessibilitySelectedRows:", uintptr(nsArray(chosen...)))
}

// TellAccess tells the elements made so far, and assistive technology,
// what changed. What a notification calls it with meanwhile is told after.
func (s *surface) TellAccess(news platform.AccessNews) {
	if s.source == nil {
		return
	}
	s.sourceNews = append(s.sourceNews, news)
	for !s.updating && !s.w.closed && !s.accessDead && len(s.sourceNews) > 0 {
		next := s.sourceNews[0]
		s.sourceNews = s.sourceNews[1:]
		s.tellNews(next)
	}
}

func (s *surface) tellNews(news platform.AccessNews) {
	withPool(func() {
		view, win := retain(s.view), retain(s.w.win)
		defer release(view)
		defer release(win)
		s.updating = true
		defer func() {
			s.updating = false
			if s.accessDead {
				s.destroyAccess()
			}
		}()
		layout := false
		var values, busy []id
		for _, nid := range news.Gone {
			el := s.elements[nid]
			if el == nil {
				continue
			}
			postNote(el.obj, "AXUIElementDestroyed")
			delete(s.w.b.byAccess, el.obj)
			delete(s.elements, nid)
			release(el.obj)
			layout = true
		}
		for _, nid := range news.Changed {
			el := s.elements[nid]
			if el == nil {
				continue
			}
			n, ok := s.source.Node(nid)
			if !ok {
				continue
			}
			o := el.node
			if textual(n.Role) && textual(o.Role) && n.Value == o.Value && (n.SelStart != o.SelStart || n.SelEnd != o.SelEnd) {
				defer postSelectionChange(el.obj, platform.SelectionChange(n.Value, o.SelStart, o.SelEnd, n.SelStart, n.SelEnd))
			}
			if el.apply(n, false) {
				values = append(values, el.obj)
			}
			if n.States&platform.AccessBusy != o.States&platform.AccessBusy {
				busy = append(busy, el.obj)
			}
			if el.filled && (!slices.Equal(el.children, s.source.Children(nid)) || rowRole(n.Role) || n.Role.Tabular()) {
				el.filled = false
				s.fill(el)
				layout = true
			}
		}
		// A node may have moved to another.
		for _, nid := range news.Changed {
			el := s.elements[nid]
			if el == nil || !el.filled {
				continue
			}
			for _, cid := range el.children {
				if c := s.elements[cid]; c != nil && c.parent != el.obj {
					c.parent = el.obj
					send(c.obj, "setAccessibilityParent:", uintptr(el.obj))
				}
			}
		}
		if s.w.closed || s.accessDead {
			return
		}
		if top := s.source.Top(); !slices.Equal(top, s.sourceTop) {
			s.sourceTop = slices.Clone(top)
			layout = true
		}
		if layout {
			postNote(s.view, "AXLayoutChanged")
		}
		for _, obj := range values {
			postNote(obj, "AXValueChanged")
		}
		for _, obj := range busy {
			postNote(obj, "AXElementBusyChanged")
		}
		if focus := s.source.Focus(); focus != s.sourceFocus {
			s.sourceFocus = focus
			if el := s.sourced(focus); el != nil {
				postNote(el.obj, "AXFocusedUIElementChanged")
			}
		}
		for _, text := range news.Announcements {
			announce(s.w.b.app, text, false)
		}
		for _, text := range news.Alerts {
			announce(s.w.b.app, text, true)
		}
	})
}
