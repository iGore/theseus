package npmgraph

import "theseus/license-checker/internal/jsvalue"

type Any struct{ identity byte }

func NewAnySentinel() *Any { return &Any{} }

type Node struct {
	ID               string
	Path             string
	Manifest         RootManifest
	Children         map[string]*Node
	Unmet            map[string]string
	Requirements     map[string]string
	Extraneous       bool
	Parent           *Node
	RealName         string
	RealPath         string
	Readme           string
	Author           Person
	Depth            int
	Root             bool
	Invalid          bool
	PeerInvalid      bool
	DependencyOrder  []string
	RequirementOrder []string
	OwnFields        []GraphField
	Link             string
	ArrayRoot        bool
	AnyRequirements  map[string]*Any
}

func NewNode() *Node {
	return &Node{Children: make(map[string]*Node), Unmet: make(map[string]string), Requirements: make(map[string]string)}
}

func NewArrayRoot() *Node {
	n := NewNode()
	n.ArrayRoot, n.Root = true, true
	n.OwnFields = []GraphField{
		{Key: "dependencies", Value: &GraphObject{}},
		{Key: "peerDependencies", Value: &GraphObject{}},
		{Key: "root", Value: true},
		{Key: "extraneous", Value: false},
	}
	return n
}

func CopyManifest(v jsvalue.Value) jsvalue.Value {
	if v.Kind == jsvalue.Array {
		a := v.Data.([]jsvalue.Value)
		c := make([]jsvalue.Value, len(a))
		for i := range a {
			c[i] = CopyManifest(a[i])
		}
		return jsvalue.NewValue(c)
	}
	if v.Kind == jsvalue.ObjectKind {
		if o, ok := v.Data.(*jsvalue.Object); ok {
			c := jsvalue.NewObject()
			for _, k := range o.OwnKeys() {
				x, _ := o.Get(k)
				c.Set(k, CopyManifest(x))
			}
			return jsvalue.NewValue(c)
		}
	}
	return v
}

func CopyRequirements(v jsvalue.Value) jsvalue.Value { return CopyManifest(v) }

// GraphField and GraphObject retain JavaScript own-property order without maps.
type GraphField struct {
	Key   string
	Value any
}
type GraphObject struct{ Fields []GraphField }
type GraphUndefined struct{}

func ReadNode(dir string) (*Node, error) {
	m, err := ReadRootManifest(dir)
	if err != nil {
		return nil, err
	}
	return &Node{ID: m.Name + "@" + m.Version, Path: dir, Manifest: m, Children: make(map[string]*Node)}, nil
}
