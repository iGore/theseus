package npmgraph

import "testing"

func TestApplyPeerRequirements(t *testing.T) {
	root := &Node{Children: map[string]*Node{"provided": {}}}
	node := &Node{Parent: root, Children: map[string]*Node{}, Manifest: RootManifest{PeerDependencies: map[string]string{"absent": "^1.0.0", "provided": "^1.0.0"}}}
	ApplyPeerRequirements(node)
	if node.Unmet["absent"] != "^1.0.0" || node.Requirements["absent"] != "^1.0.0" {
		t.Fatalf("%+v", node)
	}
	if _, ok := node.Children["provided"]; ok {
		t.Fatal("ancestor peer became local edge")
	}
	if _, ok := node.Unmet["provided"]; ok {
		t.Fatal("ancestor peer became unmet")
	}
}

func TestApplyPeerMismatch(t *testing.T) {
	provided := &Node{Manifest: RootManifest{Version: "2.0.0"}}
	root := &Node{Children: map[string]*Node{"provided": provided}}
	client := &Node{Parent: root, Children: map[string]*Node{}, Manifest: RootManifest{PeerDependencies: map[string]string{"provided": "^1.0.0"}}}
	ApplyPeerRequirements(client)
	if !provided.PeerInvalid {
		t.Fatal("mismatched ancestor peer was not marked invalid")
	}
}

func TestApplyMissingPeerWithoutAncestor(t *testing.T) {
	n := NewNode()
	n.Manifest.PeerDependencies = map[string]string{"absent": "^1.0.0"}
	ApplyPeerRequirements(n)
	if n.Unmet["absent"] != "^1.0.0" {
		t.Fatal(n.Unmet)
	}
}
