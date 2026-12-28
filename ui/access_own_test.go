package ui

import (
	"testing"

	"github.com/egoist/mygo/internal/platform"
)

// A window whose app tells its own tree tells that alone, tells it again when
// asked to without painting, and hands the app what is asked of its nodes.
func TestOwnAccess(t *testing.T) {
	name, made := "first", 0
	var asked AccessRequest
	var c *Context
	tt := NewTester(func() {
		c = Current()
		c.OwnAccess(func(t *AccessTree) {
			made++
			t.Nodes = append(t.Nodes, AccessNode{ID: 7, Label: name, Actions: ActionPress})
		}, func(r AccessRequest) { asked = r })
		Button("an element's")
	}, 300, 100)
	tt.Frame()
	names := func() (l []string) {
		for _, n := range tt.AccessAll() {
			l = append(l, n.Name)
		}
		return
	}
	if l := names(); len(l) != 1 || l[0] != "first" {
		t.Fatalf("told %q", l)
	}
	name = "second"
	c.AccessChanged()
	tt.Frame()
	if l := names(); len(l) != 1 || l[0] != "second" {
		t.Fatalf("told after the change %q", l)
	}
	tt.send(platform.SurfaceEvent{Kind: platform.AccessAction, ID: 7, Action: AccessPress})
	if asked.ID != 7 || asked.Action != AccessPress {
		t.Fatalf("asked %+v", asked)
	}
}
