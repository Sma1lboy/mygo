package platform

// AccessSource answers what assistive technology asks of a surface whose
// content describes itself, node by node, as it is asked, rather than
// with an AccessTree each frame. All of it runs on the main thread.
type AccessSource interface {
	// Asked runs each time something inside the surface is asked for.
	Asked()
	// Top are the nodes at the top, Children those inside a node, in
	// reading order, and Parent the node around one, 0 at the top.
	Top() []uint64
	Children(id uint64) []uint64
	Parent(id uint64) uint64
	// Node describes a node, but for its Parent and Bounds; false for one
	// that is gone.
	Node(id uint64) (AccessNode, bool)
	// Bounds is where a node shows, and At the innermost node at a point.
	Bounds(id uint64) RectF
	At(x, y float64) uint64
	// Focus is the node with the keyboard's focus, 0 for none.
	Focus() uint64
	// Act does what is asked of a node.
	Act(r AccessRequest)
}

// AccessRequest is what assistive technology asks of a node of an
// AccessSource: Text is what to set or insert, From and To the runes to
// select.
type AccessRequest struct {
	ID       uint64
	Action   AccessActionKind
	Text     string
	From, To int
}

// AccessNews is what changed in an AccessSource: the nodes that changed,
// themselves or what is right inside them, those that are gone, and what
// to read out, after what is being read (Announcements) or at once
// (Alerts).
type AccessNews struct {
	Changed, Gone         []uint64
	Announcements, Alerts []string
}

// SourcedSurface is a surface that takes an AccessSource.
type SourcedSurface interface {
	SetAccessSource(s AccessSource)
	TellAccess(n AccessNews)
}
