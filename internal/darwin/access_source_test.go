//go:build darwin && !ios

package darwin

import (
	"testing"

	"github.com/egoist/mygo/internal/platform"
)

// testSource is a group holding buttons.
type testSource struct {
	kids  []uint64
	names map[uint64]string
	made  map[uint64]int
	asked int
	focus uint64
	did   platform.AccessRequest
}

func (t *testSource) Asked()        { t.asked++ }
func (t *testSource) Top() []uint64 { return []uint64{1} }
func (t *testSource) Children(id uint64) []uint64 {
	if id == 1 {
		return t.kids
	}
	return nil
}
func (t *testSource) Parent(id uint64) uint64 {
	if id == 1 {
		return 0
	}
	return 1
}
func (t *testSource) Node(id uint64) (platform.AccessNode, bool) {
	t.made[id]++
	if id == 1 {
		return platform.AccessNode{ID: 1, Role: platform.RoleGroup}, true
	}
	name, ok := t.names[id]
	return platform.AccessNode{ID: id, Role: platform.RoleButton, Label: name, Actions: platform.ActionPress}, ok
}
func (t *testSource) Bounds(uint64) platform.RectF { return platform.RectF{} }
func (t *testSource) At(float64, float64) uint64   { return 3 }
func (t *testSource) Focus() uint64                { return t.focus }
func (t *testSource) Act(r platform.AccessRequest) { t.did = r }

func sourceFixture(t *testing.T) (*surface, *testSource) {
	s := accessFixture(t)
	src := &testSource{kids: []uint64{2, 3}, names: map[uint64]string{2: "two", 3: "three"}, made: map[uint64]int{}}
	s.SetAccessSource(src)
	return s, src
}

// Elements are made as they are asked for, news reaches those made, and
// what is asked of one reaches the source.
func TestAccessSourceMakesWhatIsAskedFor(t *testing.T) {
	s, src := sourceFixture(t)
	withPool(func() {
		s.TellAccess(platform.AccessNews{Changed: []uint64{1, 2, 3}})
		if len(s.elements) != 0 {
			t.Fatalf("%d elements made before any was asked for", len(s.elements))
		}
		root := s.sourced(1).obj
		if len(s.elements) != 1 {
			t.Fatalf("asking for the group made %d elements", len(s.elements))
		}
		kids := send(root, "accessibilityChildren")
		if n := sendInt(kids, "count"); n != 2 || src.asked == 0 {
			t.Fatalf("the group has %d children, asked %d times", n, src.asked)
		}
		two := s.elements[2].obj
		if send(two, "accessibilityParent") != root {
			t.Fatal("a button is not inside its group")
		}
		send(two, "accessibilityPerformPress")
		if src.did.ID != 2 || src.did.Action != platform.AccessPress {
			t.Fatalf("pressing asked %+v", src.did)
		}
		src.names[2] = "second"
		src.kids = []uint64{2, 4}
		src.names[4] = "four"
		s.TellAccess(platform.AccessNews{Changed: []uint64{1, 2, 4}, Gone: []uint64{3}})
		if got := stringOf(send(two, "accessibilityTitle")); got != "second" {
			t.Fatalf("the button is called %q", got)
		}
		if s.elements[3] != nil || s.elements[4] == nil || sendInt(send(root, "accessibilityChildren"), "count") != 2 || len(s.w.b.byAccess) != 3 {
			t.Fatal("the group does not hold what the source says")
		}
	})
}

// News given while a notification of earlier news is posted is told after.
func TestAccessSourceQueuesNews(t *testing.T) {
	s, src := sourceFixture(t)
	withPool(func() {
		root := s.sourced(1).obj
		send(root, "accessibilityChildren")
		gone, called := s.elements[2].obj, false
		observeAccessNotes(t, func(obj id) {
			if obj == gone && !called {
				called = true
				src.names[3] = "later"
				s.TellAccess(platform.AccessNews{Changed: []uint64{3}})
			}
		})
		src.kids = []uint64{3}
		delete(src.names, 2)
		s.TellAccess(platform.AccessNews{Changed: []uint64{1}, Gone: []uint64{2}})
		if got := stringOf(send(s.elements[3].obj, "accessibilityTitle")); !called || got != "later" || s.updating || len(s.sourceNews) != 0 {
			t.Fatalf("called %v, the button is called %q", called, got)
		}
	})
}
