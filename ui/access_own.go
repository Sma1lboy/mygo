package ui

import "github.com/egoist/mygo/internal/platform"

// What a view that keeps its own document, as a page laid out by the
// app's own engine, tells assistive technology in place of what its
// elements would (Context.OwnAccess).
type (
	AccessNode       = platform.AccessNode
	AccessStates     = platform.AccessStates
	AccessActions    = platform.AccessActions
	AccessActionKind = platform.AccessActionKind
	AccessRequest    = platform.AccessRequest
	AccessNews       = platform.AccessNews
	AccessSource     = platform.AccessSource
	AccessRect       = platform.RectF
)

// The states of a node.
const (
	AccessFocusable       = platform.AccessFocusable
	AccessDisabled        = platform.AccessDisabled
	AccessChecked         = platform.AccessChecked
	AccessMixed           = platform.AccessMixed
	AccessSelected        = platform.AccessSelected
	AccessExpanded        = platform.AccessExpanded
	AccessMultiline       = platform.AccessMultiline
	AccessPassword        = platform.AccessPassword
	AccessReadOnly        = platform.AccessReadOnly
	AccessSelectable      = platform.AccessSelectable
	AccessOffscreen       = platform.AccessOffscreen
	AccessMultiselectable = platform.AccessMultiselectable
	AccessSearch          = platform.AccessSearch
	AccessInvalid         = platform.AccessInvalid
	AccessSortAscending   = platform.AccessSortAscending
	AccessSortDescending  = platform.AccessSortDescending
	AccessSortOther       = platform.AccessSortOther
	AccessExpandable      = platform.AccessExpandable
	AccessVertical        = platform.AccessVertical
	AccessHorizontal      = platform.AccessHorizontal
	AccessBusy            = platform.AccessBusy
)

// What assistive technology may do to a node.
const (
	ActionPress          = platform.ActionPress
	ActionFocus          = platform.ActionFocus
	ActionIncrement      = platform.ActionIncrement
	ActionDecrement      = platform.ActionDecrement
	ActionSetValue       = platform.ActionSetValue
	ActionScrollIntoView = platform.ActionScrollIntoView
	ActionExpand         = platform.ActionExpand
)

// What it asks for.
const (
	AccessPress          = platform.AccessPress
	AccessFocus          = platform.AccessFocus
	AccessIncrement      = platform.AccessIncrement
	AccessDecrement      = platform.AccessDecrement
	AccessSetValue       = platform.AccessSetValue
	AccessScrollIntoView = platform.AccessScrollIntoView
	AccessExpand         = platform.AccessExpand
	AccessCollapse       = platform.AccessCollapse
	AccessSelectText     = platform.AccessSelectText
	AccessInsertText     = platform.AccessInsertText
)

// ownAccess tells the platform a source's nodes as it reads them.
type ownAccess struct{ AccessSource }

func (o ownAccess) Node(id uint64) (AccessNode, bool) {
	n, ok := o.AccessSource.Node(id)
	if ok {
		t := platform.AccessTree{Nodes: []AccessNode{n}}
		platformChoice(&t)
		n = t.Nodes[0]
	}
	return n, ok
}

// OwnAccess has s answer assistive technology in place of the elements of
// the window, whose tree is then never made, and returns what tells it
// what changed: call it on the main thread. It returns nil where the
// platform cannot (all but macOS).
func (c *Context) OwnAccess(s AccessSource) func(AccessNews) {
	h, ok := c.e.host.(*windowHost)
	if !ok {
		return nil
	}
	surface, ok := h.conn.Surface.(platform.SourcedSurface)
	if !ok {
		return nil
	}
	surface.SetAccessSource(ownAccess{s})
	return surface.TellAccess
}
