package installed

import "theseus/license-checker/internal/jsvalue"

// Edge distinguishes node references from unresolved range values.
type Edge struct {
	Name  string
	Node  *Node
	Range jsvalue.Value
}
type Node struct {
	Manifest                                             *jsvalue.Object
	Dependencies, PeerDependencies, OriginalDependencies []Edge
	Parent                                               *Node
	Path, RealPath, Link, RealName                       string
	Depth                                                int
	Invalid, PeerInvalid, Extraneous, Root               bool
}

func NewNode() *Node {
	return &Node{Manifest: jsvalue.NewObject(), Dependencies: []Edge{}, PeerDependencies: []Edge{}, OriginalDependencies: []Edge{}}
}
