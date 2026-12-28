package installed

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"theseus/license-checker/internal/diag"
	"theseus/license-checker/internal/evidence"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/localfs"
	"theseus/license-checker/internal/npmmanifest"
	"theseus/license-checker/internal/npmsemver"
)

type Resolver struct {
	Logger   *diag.Loggers
	FS       evidence.FS
	Options  Options
	mu       sync.Mutex
	seen     map[string]*Node
	expanded map[*Node]bool
}

func edgesFrom(o *jsvalue.Object, key string) []Edge {
	out := []Edge{}
	v, _ := o.Get(key)
	if v.Kind == jsvalue.ObjectKind {
		for _, k := range v.Object.Keys() {
			x, _ := v.Object.Get(k)
			out = append(out, Edge{Name: k, Range: x})
		}
	}
	return out
}
func (r *Resolver) LoadNode(folder string, parent *Node, depth int) (*Node, error) {
	var fs evidence.FS = r.FS
	if fs == nil {
		fs = localfs.OS{}
	}
	info, statErr := fs.Lstat(folder)
	real := folder
	if statErr == nil {
		realpath := (localfs.OS{}).Realpath
		if f, ok := fs.(interface{ Realpath(string) (string, error) }); ok {
			realpath = f.Realpath
		}
		p, e := realpath(folder)
		if r.Logger != nil {
			if e != nil {
				r.Logger.Resolver("realpath(%j) = %j", folder, jsvalue.Undefined())
			} else {
				r.Logger.Resolver("realpath(%j) = %j", folder, p)
			}
		}
		if e != nil {
			return nil, nil
		}
		real = p
	} else if parent != nil {
		return nil, nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.seen == nil {
		r.seen = map[string]*Node{}
	}
	if n := r.seen[real]; n != nil {
		return n, nil
	}
	o, e := (&npmmanifest.Reader{ReadFile: fs.ReadFile}).Read(filepath.Join(folder, "package.json"))
	if e != nil && parent != nil {
		return nil, nil
	}
	n := NewNode()
	if e == nil {
		n.Manifest = o
		n.Dependencies = edgesFrom(o, "dependencies")
		n.PeerDependencies = edgesFrom(o, "peerDependencies")
	}
	n.OriginalDependencies = append([]Edge{}, n.Dependencies...)
	n.Path = folder
	if p, ok := n.Manifest.Get("path"); ok && jsvalue.Truthy(p) {
		n.Path = jsvalue.ToString(p)
	}
	n.RealPath = real
	n.Depth = depth
	n.Extraneous = true
	name, _ := n.Manifest.Get("name")
	n.RealName = name.Text
	if parent != nil {
		if realName, err := filepath.Rel(filepath.Join(parent.Path, "node_modules"), folder); err == nil {
			n.RealName = filepath.ToSlash(realName)
			if name.Text != n.RealName {
				n.Invalid = true
			}
		}
	}
	if info != nil && info.Mode()&os.ModeSymlink != 0 {
		n.Link = real
	} else {
		n.Parent = parent
	}
	r.seen[real] = n
	return n, nil
}
func findEdge(edges []Edge, name string) Edge {
	for _, e := range edges {
		if e.Name == name {
			return e
		}
	}
	return Edge{Name: name}
}
func putEdge(edges []Edge, e Edge) []Edge {
	for i := range edges {
		if edges[i].Name == e.Name {
			edges[i] = e
			return edges
		}
	}
	return append(edges, e)
}
func (r *Resolver) LoadChildren(n *Node) error {
	r.mu.Lock()
	if r.expanded == nil {
		r.expanded = map[*Node]bool{}
	}
	if r.expanded[n] {
		r.mu.Unlock()
		return nil
	}
	r.expanded[n] = true
	r.mu.Unlock()
	var fs evidence.FS = r.FS
	if fs == nil {
		fs = localfs.OS{}
	}
	kids, e := readScopedFS(filepath.Join(n.Path, "node_modules"), fs, r.Logger)
	if e != nil {
		kids = []string{}
	}
	visible := kids[:0]
	for _, name := range kids {
		if !strings.HasPrefix(name, ".") {
			visible = append(visible, name)
		}
	}
	kids = visible
	if r.Logger != nil {
		var name any
		if n.Depth > 0 {
			name = n.RealName
		}
		r.Logger.Resolver("next", kids, "object", name, n.RealPath)
	}
	if n.Depth == 0 {
		v, _ := n.Manifest.Get("name")
		if !jsvalue.Truthy(v) {
			for _, name := range kids {
				n.Dependencies = putEdge(n.Dependencies, Edge{Name: name, Range: jsvalue.ObjectValue(jsvalue.NewObject())})
			}
			n.OriginalDependencies = append([]Edge{}, n.Dependencies...)
		}
	}
	if r.Logger != nil && r.Logger.ResolverEnabled {
		r.Logger.ResolverValue(debugEdges(n.Dependencies))
	}
	depth := math.Inf(1)
	if r.Options.Depth != nil {
		depth = *r.Options.Depth
	}
	if float64(n.Depth) > depth && len(kids) > 0 {
		n.Dependencies = []Edge{}
		return nil
	}
	type result struct {
		name string
		node *Node
	}
	ch := make(chan result, len(kids))
	for _, name := range kids {
		go func(name string) {
			child, _ := r.LoadNode(filepath.Join(n.Path, "node_modules", name), n, n.Depth+1)
			if child != nil {
				if err := r.LoadChildren(child); err != nil {
					child = nil
				}
			}
			ch <- result{name, child}
		}(name)
	}
	for range kids {
		v := <-ch
		if v.node == nil {
			continue
		}
		edge := findEdge(n.Dependencies, v.name)
		if edge.Range.Kind == jsvalue.StringKind && npmsemver.ValidRange(edge.Range.Text) {
			version, _ := v.node.Manifest.Get("version")
			parsed, e := npmsemver.ParseVersion(version.Text, true)
			rng, re := npmsemver.ParseRange(edge.Range.Text)
			if e != nil || re != nil || !npmsemver.Satisfies(parsed, rng) {
				v.node.Invalid = true
			}
		}
		n.Dependencies = putEdge(n.Dependencies, Edge{Name: v.node.RealName, Node: v.node})
	}
	optional, _ := n.Manifest.Get("optionalDependencies")
	if optional.Kind == jsvalue.ObjectKind {
		for _, k := range optional.Object.Keys() {
			edge := findEdge(n.Dependencies, k)
			if edge.Node == nil && edge.Range.Kind == jsvalue.StringKind {
				for i := range n.Dependencies {
					if n.Dependencies[i].Name == k {
						n.Dependencies = append(n.Dependencies[:i], n.Dependencies[i+1:]...)
						break
					}
				}
			}
		}
	}
	return nil
}
