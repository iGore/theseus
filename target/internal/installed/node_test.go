package installed

import "testing"

func TestNewNode(t *testing.T) {
	n := NewNode()
	if len(n.Dependencies) != 0 || len(n.PeerDependencies) != 0 || n.Parent != nil {
		t.Fatal(n)
	}
	n.Dependencies = append(n.Dependencies, Edge{Name: "self", Node: n})
	if n.Dependencies[0].Node != n {
		t.Fatal("identity")
	}
}
