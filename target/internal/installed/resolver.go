package installed

import (
	"path/filepath"
	"theseus/license-checker/internal/jsvalue"
)

func (r *Resolver) Resolve(folder string, opts Options) (*Node, error) {
	folder, e := filepath.Abs(folder)
	if e != nil {
		return nil, e
	}
	r.mu.Lock()
	r.Options = CloneOptions(opts)
	r.seen = map[string]*Node{}
	r.expanded = map[*Node]bool{}
	r.mu.Unlock()
	n, e := r.LoadNode(folder, nil, 0)
	if e != nil {
		return nil, e
	}
	if n == nil {
		n = NewNode()
		n.Path = folder
	}
	if e = r.LoadChildren(n); e != nil {
		return nil, e
	}
	visited := map[*Node]bool{}
	var walk func(*Node)
	walk = func(cur *Node) {
		if cur == nil || visited[cur] {
			return
		}
		visited[cur] = true
		if len(cur.Dependencies) == 0 && r.Logger != nil && r.Logger.ResolverEnabled {
			parent := jsvalue.Null()
			if cur.Parent != nil {
				parent, _ = cur.Parent.Manifest.Get("name")
			}
			name, _ := cur.Manifest.Get("name")
			r.Logger.Resolver("find unmet parent=%s obj=", parent, name)
			r.Logger.ResolverValue(debugEdges(cur.Dependencies))
		}
		for _, edge := range append([]Edge{}, cur.Dependencies...) {
			if edge.Node != nil {
				for _, d := range append([]Edge{}, edge.Node.Dependencies...) {
					r.ResolveDependency(edge.Node, d.Name)
				}
				r.ResolvePeers(edge.Node)
			}
		}
		for _, edge := range append([]Edge{}, cur.Dependencies...) {
			if edge.Node != nil {
				walk(edge.Node)
			}
		}
		for _, edge := range append([]Edge{}, cur.Dependencies...) {
			r.ResolveDependency(cur, edge.Name)
		}
		r.ResolvePeers(cur)
	}
	walk(n)
	n.Root = true
	r.MarkRequired(n, r.Options.Dev)
	return n, nil
}
