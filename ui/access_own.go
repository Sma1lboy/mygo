package ui

import "github.com/egoist/mygo/internal/platform"

// What a view that keeps its own document, as a page laid out by the
// app's own engine, tells assistive technology in place of what its
// elements would (Context.OwnAccess).
type (
	AccessTree       = platform.AccessTree
	AccessNode       = platform.AccessNode
	AccessStates     = platform.AccessStates
	AccessActions    = platform.AccessActions
	AccessActionKind = platform.AccessActionKind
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

// AccessRequest is what assistive technology asks of a node of an own
// tree: Text is what to set or insert, From and To the runes to select.
type AccessRequest struct {
	ID       uint64
	Action   AccessActionKind
	Text     string
	From, To int
}

type ownAccess struct {
	tree func(t *AccessTree)
	act  func(r AccessRequest)
}

// OwnAccess has tree fill in all that assistive technology reads of the
// window, in place of the tree made of its elements, and act do what it
// asks of a node. tree gets an empty tree with the memory of an earlier
// one, and sets what is to be read out too (Announcements, Alerts): the
// window reads no live regions of its own. It runs on the main thread, in
// frames, only while assistive technology reads the window; AccessChanged
// has it run again.
func (c *Context) OwnAccess(tree func(t *AccessTree), act func(r AccessRequest)) {
	c.e.accessOwn = &ownAccess{tree, act}
}

// AccessChanged has assistive technology told what changed, painting
// nothing. It does nothing while none reads the window.
func (c *Context) AccessChanged() { c.e.mark(c.e.root, dirtyAccess) }

// OnAccessAsked has fn run on the main thread each time assistive
// technology asks for something of a window: an app can stop keeping up
// what nobody asked for in a while.
func OnAccessAsked(fn func()) { platform.AccessAsked = fn }
