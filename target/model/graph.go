package model

// Edge is a logical dependency: Node or an unresolved manifest value.
type Edge struct {
	Name  string
	Node  *Node
	Unmet Value
}

// Node preserves a mutable manifest view and shared/cyclic logical edges.
// Call Sync after changing annotations or Edges, before exposing the view.
type Node struct {
	Manifest                 PropertyView
	Path, RealPath, RealName string
	RealNameValue            Value
	// ReadFailure denotes read-installed next's callback(null, []) child.
	// It receives logical dependency/peer bags, not acquisition annotations.
	ReadFailure                                  bool
	Parent                                       *Node
	Root, Extraneous, Link, Invalid, PeerInvalid bool
	Depth                                        int
	Declarations                                 *Object
	Edges                                        []Edge
}

// NewNode takes ownership of the manifest without copying arbitrary metadata.
func NewNode(manifest PropertyView) *Node {
	if manifest == nil {
		manifest = NewObject()
	}
	return &Node{Manifest: manifest}
}

// Dependency returns the named logical edge, if present.
func (n *Node) Dependency(name string) (Edge, bool) {
	for _, e := range n.Edges {
		if e.Name == name {
			return e, true
		}
	}
	return Edge{}, false
}

// SetEdge overwrites in place, preserving Object.keys ordering at the view.
func (n *Node) SetEdge(e Edge) {
	for i := range n.Edges {
		if n.Edges[i].Name == e.Name {
			n.Edges[i] = e
			return
		}
	}
	n.Edges = append(n.Edges, e)
}

// DeleteEdge removes a dependency slot.
func (n *Node) DeleteEdge(name string) {
	for i, e := range n.Edges {
		if e.Name == name {
			n.Edges = append(n.Edges[:i], n.Edges[i+1:]...)
			return
		}
	}
}

// Sync reflects annotations and references into the same manifest object. It
// never recursively copies children, so cycles and later README writes survive.
func (n *Node) Sync() PropertyView {
	if n.Manifest == nil {
		n.Manifest = NewObject()
	}
	o := n.Manifest
	if n.ReadFailure {
		n.syncEdges(o)
		return o
	}
	if !Truthy(o.Get("path")) {
		o.Set("path", String(n.Path))
	}
	o.Set("realPath", String(n.RealPath))
	realName := n.RealNameValue
	if realName.Kind() == UndefinedKind && n.RealName != "" {
		realName = String(n.RealName)
	}
	o.Set("realName", realName)
	if n.Link {
		o.Set("link", String(n.RealPath))
	} else {
		o.Set("link", Undefined())
	}
	if n.Parent != nil {
		o.Set("parent", n.Parent.Manifest.Value())
	}
	o.Set("depth", Number(float64(n.Depth)))
	o.Set("extraneous", Bool(n.Extraneous))
	for _, x := range []struct {
		k string
		b bool
	}{{"root", n.Root}, {"invalid", n.Invalid}, {"peerInvalid", n.PeerInvalid}} {
		if x.b {
			o.Set(x.k, Bool(true))
		}
	}
	if n.Declarations != nil {
		o.Set("_dependencies", ObjectValue(n.Declarations))
	}
	n.syncEdges(o)
	return o
}

func (n *Node) syncEdges(o PropertyView) {
	d := o.Get("dependencies").Object()
	if d == nil {
		d = NewObject()
		o.Set("dependencies", ObjectValue(d))
	}
	for _, k := range d.Keys() {
		if _, ok := n.Dependency(k); !ok {
			d.Delete(k)
		}
	}
	for _, e := range n.Edges {
		v := e.Unmet
		if e.Node != nil {
			v = e.Node.Manifest.Value()
		}
		d.Set(e.Name, v)
	}
}

// ResolveOptions is an un-defaulted view. Resolver alone interprets Depth.
type ResolveOptions struct {
	Start, Depth Value
	Dev          bool
	Log          func(string, ...Value)
}
