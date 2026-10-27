package installed

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"path"
	"sort"
	"strconv"
	"strings"
	"theseus.local/licensechecker/model"
)

// Resolver allocates all identity, inheritance and warning state per Resolve.
// Unlike the legacy module-global riSeen, repeated scans never retain nodes.
type Resolver struct {
	fs         FS
	normalizer ManifestReader
	versions   Versions
}

// New binds immutable collaborators; construction performs no IO.
func New(fs FS, normalizer ManifestReader, versions Versions) *Resolver {
	return &Resolver{fs, normalizer, versions}
}

type session struct {
	r              *Resolver
	ctx            context.Context
	o              model.ResolveOptions
	limit          float64
	real           map[string]*model.Node
	unmet, inherit map[*model.Node]bool
}

// Resolve builds an invocation-local logical graph with shared physical nodes.
func (r *Resolver) Resolve(ctx context.Context, o model.ResolveOptions) (*model.Node, error) {
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	if o.Start.Kind() != model.StringKind {
		return nil, &model.Fault{Kind: "Type", Stage: "resolve", Operation: "path", Message: "start must be a string"}
	}
	limit := math.Inf(1)
	if o.Depth.Kind() == model.NumberKind {
		limit = math.Max(0, o.Depth.Number())
	}
	s := session{r: r, ctx: ctx, o: o, limit: limit, real: map[string]*model.Node{}, unmet: map[*model.Node]bool{}, inherit: map[*model.Node]bool{}}
	n, e := s.read(o.Start.String(), nil, "", model.Undefined(), 0, false)
	if e != nil || n == nil {
		return n, e
	}
	s.inheritance(n)
	n.Root = true
	s.unmark(n)
	for _, v := range s.real {
		v.Sync()
	}
	n.Sync()
	return n, ctx.Err()
}
func (s *session) inventory(dir string) []string {
	names, e := s.r.fs.ReadDirNames(s.ctx, path.Join(dir, "node_modules"))
	if e != nil {
		return nil
	}
	out := []string{}
	for _, name := range names {
		if strings.HasPrefix(name, ".") {
			continue
		}
		if strings.HasPrefix(name, "@") {
			subs, e := s.r.fs.ReadDirNames(s.ctx, path.Join(dir, "node_modules", name))
			if e != nil {
				return nil
			}
			for _, sub := range subs {
				if sub != "" && sub != "." && sub != ".." {
					out = append(out, name+"/"+sub)
				}
			}
		} else {
			out = append(out, name)
		}
	}
	// readdir-scoped-modules applies its own JS lexical sort after expansion;
	// the native FS adapter itself still must not sort directory listings.
	sort.SliceStable(out, func(i, j int) bool { return model.JSCompare(out[i], out[j]) < 0 })
	return out
}
func (s *session) read(folder string, parent *model.Node, name string, req model.Value, depth int, any bool) (*model.Node, error) {
	if e := s.ctx.Err(); e != nil {
		return nil, e
	}
	names := s.inventory(folder)
	v, err := s.r.normalizer.Read(s.ctx, path.Join(folder, "package.json"))
	var terminal interface{ Terminal() bool }
	if errors.As(err, &terminal) && terminal.Terminal() {
		// Extras property access is outside read-json final's normalization catch.
		return nil, err
	}
	if e := s.ctx.Err(); e != nil {
		return nil, e
	}
	synthetic := parent == nil && err != nil
	if err != nil && !synthetic {
		return nil, nil
	}
	st, e := s.r.fs.Lstat(s.ctx, folder)
	if e != nil {
		return nil, s.ctx.Err()
	}
	real, e := s.r.fs.Realpath(s.ctx, folder)
	if e != nil {
		return nil, s.ctx.Err()
	}
	if cached := s.real[real]; cached != nil {
		return cached, nil
	}
	v = copyManifest(v)
	o := model.ManifestView(v)
	if synthetic {
		o = model.NewObject()
		o.Set("dependencies", model.ObjectValue(model.NewObject()))
		o.Set("path", model.String(folder))
	}
	if o == nil {
		return nil, nil
	}
	n := model.NewNode(o)
	n.RealName = name
	n.RealNameValue = model.String(name)
	if name == "" {
		n.RealName = o.Get("name").String()
		n.RealNameValue = o.Get("name")
	}
	n.Invalid = name != "" && o.Get("name").String() != name
	n.Path = folder
	if truth(o, "path") {
		n.Path = stringOf(o.Get("path"))
	}
	n.RealPath = real
	n.Link = st.Mode()&fs.ModeSymlink != 0
	if !n.Link {
		n.Parent = parent
	}
	n.Depth = depth
	n.Extraneous = true
	d := obj(o, "dependencies")
	if d == nil {
		d = model.NewObject()
	}
	if synthetic {
		anyRequirement := model.ObjectValue(model.NewObject())
		for _, k := range names {
			d.Set(k, anyRequirement)
		}
	}
	n.Declarations = clone(d)
	for _, k := range d.Keys() {
		n.SetEdge(model.Edge{Name: k, Unmet: d.Get(k)})
	}
	if any {
		req = o.Get("version")
	}
	if req.Kind() == model.StringKind && s.r.versions.ValidRange(req.String()) && !s.r.versions.Satisfies(o.Get("version").String(), req.String()) {
		n.Invalid = true
	}
	s.real[real] = n
	n.Sync()
	// asyncMap's depth branch clears the parent once per installed child, then
	// returns that same parent as each callback child. Keep the resulting self edge.
	children := []*model.Node{}
	for _, k := range names {
		if float64(depth) > s.limit {
			n.Edges = nil
			children = append(children, n)
			continue
		}
		edge, _ := n.Dependency(k)
		c, e := s.read(path.Join(folder, "node_modules", k), n, k, edge.Unmet, depth+1, synthetic)
		if e != nil {
			return n, e
		}
		if c == nil {
			c = model.NewNode(model.NewArray())
			c.ReadFailure = true
			c.RealName = "undefined"
		}
		children = append(children, c)
	}
	for _, c := range children {
		n.SetEdge(model.Edge{Name: c.RealName, Node: c})
	}
	if optional := obj(o, "optionalDependencies"); optional != nil {
		for _, k := range optional.Keys() {
			if edge, ok := n.Dependency(k); ok && edge.Node == nil && edge.Unmet.Kind() == model.StringKind {
				n.DeleteEdge(k)
			}
		}
	}
	n.Sync()
	return n, nil
}

// copyManifest is read-installed's recursive copy, not an object projection.
// Array.map copies present indexed slots only (including explicit undefined),
// dropping named metadata and preserving holes/length. Object for-in materializes
// inherited enumerable fields and uses ordinary assignment, including __proto__.
func copyManifest(v model.Value) model.Value {
	if a := v.Array(); a != nil {
		b := model.NewArray(make([]model.Value, len(a.Elements))...)
		for i := range a.Elements {
			x, present := a.LookupIndex(i)
			if !present {
				// map uses HasProperty, so an inherited indexed data property is
				// visited even when the array has a hole at this index.
				key := strconv.Itoa(i)
				for _, k := range a.Properties.EnumerableKeys() {
					if k == key {
						x = property(v, key)
						present = true
						break
					}
				}
			}
			if !present {
				b.DeleteIndex(i)
				continue
			}
			b.Set(strconv.Itoa(i), copyManifest(x))
		}
		return model.ArrayValue(b)
	}
	if o := v.Object(); o != nil {
		b := model.NewObject()
		for _, k := range o.EnumerableKeys() {
			b.OrdinarySet(k, copyManifest(o.OrdinaryGet(k)))
		}
		return model.ObjectValue(b)
	}
	return v
}
func (s *session) find(n *model.Node, name string) *model.Node {
	seen := map[*model.Node]bool{}
	for n != nil && !seen[n] {
		seen[n] = true
		if e, ok := n.Dependency(name); ok && e.Node != nil {
			return e.Node
		}
		if !n.ReadFailure && n.RealName == name {
			return n
		}
		if n.Link {
			break
		}
		n = n.Parent
	}
	return nil
}
func (s *session) inheritance(n *model.Node) {
	if n == nil || s.inherit[n] {
		return
	}
	s.inherit[n] = true
	for _, e := range n.Edges {
		s.findUnmet(e.Node)
	}
	for _, e := range n.Edges {
		s.inheritance(e.Node)
	}
	s.findUnmet(n)
}
func (s *session) findUnmet(n *model.Node) {
	if n == nil || s.unmet[n] {
		return
	}
	s.unmet[n] = true
	if n.ReadFailure {
		n.Sync()
	}
	for _, e := range append([]model.Edge(nil), n.Edges...) {
		if e.Node != nil || e.Unmet.Kind() != model.StringKind {
			continue
		}
		found := s.find(n, e.Name)
		if found == nil {
			continue
		}
		if s.r.versions.ValidRange(e.Unmet.String()) && !s.r.versions.Satisfies(found.Manifest.Get("version").String(), e.Unmet.String()) {
			found.Invalid = true
			if s.o.Log != nil {
				s.o.Log("unmet dependency", model.String(fmt.Sprintf("%s requires %s@'%s' but will load\n%s,\nwhich is version %s", n.Path, e.Name, e.Unmet.String(), found.Path, found.Manifest.Get("version").String())))
			}
		}
		n.SetEdge(model.Edge{Name: e.Name, Node: found})
	}
	peers := obj(n.Manifest, "peerDependencies")
	if peers == nil {
		peers = model.NewObject()
		if !truth(n.Manifest, "peerDependencies") {
			n.Manifest.Set("peerDependencies", model.ObjectValue(peers))
		}
	}
	for _, k := range peers.Keys() {
		var found *model.Node
		if n.Parent == nil {
			e, _ := n.Dependency(k)
			found = e.Node
		} else {
			seen := map[*model.Node]bool{}
			for p := n.Parent; p != nil && !seen[p]; {
				seen[p] = true
				e, _ := p.Dependency(k)
				if e.Node != nil {
					found = e.Node
					break
				}
				if p.Link {
					break
				}
				p = p.Parent
			}
		}
		if found == nil {
			n.SetEdge(model.Edge{Name: k, Unmet: peers.Get(k)})
		} else if !s.r.versions.Satisfies(found.Manifest.Get("version").String(), stringOf(peers.Get(k))) {
			found.PeerInvalid = true
		}
	}
	n.Sync()
}
func (s *session) unmark(n *model.Node) {
	n.Extraneous = false
	d := n.Declarations
	if d == nil {
		d = model.NewObject()
		n.Declarations = d
	}
	if s.o.Dev && (n.Root || n.Link) {
		if dev := obj(n.Manifest, "devDependencies"); dev != nil {
			for _, k := range dev.Keys() {
				d.Set(k, dev.Get(k))
			}
		}
	}
	if peers := obj(n.Manifest, "peerDependencies"); peers != nil {
		for _, k := range peers.Keys() {
			d.Set(k, peers.Get(k))
		}
	}
	for _, k := range d.Keys() {
		if c := s.find(n, k); c != nil && c.Extraneous {
			s.unmark(c)
		}
	}
	n.Sync()
}
