package installed

import (
	"fmt"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/npmsemver"
)

func findDep(n *Node, name string) *Node {
	for p := n; p != nil; {
		e := findEdge(p.Dependencies, name)
		if e.Node != nil {
			return e.Node
		}
		if p.RealName == name {
			return p
		}
		if p.Link != "" {
			break
		}
		p = p.Parent
	}
	return nil
}
func satisfies(n *Node, rng string) bool {
	v, _ := n.Manifest.Get("version")
	version, e := npmsemver.ParseVersion(v.Text, true)
	r, re := npmsemver.ParseRange(rng)
	return e == nil && re == nil && npmsemver.Satisfies(version, r)
}
func (r *Resolver) ResolveDependency(n *Node, name string) Edge {
	e := findEdge(n.Dependencies, name)
	if e.Node != nil || e.Range.Kind != jsvalue.StringKind {
		return e
	}
	if r.Logger != nil && r.Logger.ResolverEnabled {
		parent := jsvalue.Null()
		if n.Parent != nil {
			parent, _ = n.Parent.Manifest.Get("name")
		}
		objectName, _ := n.Manifest.Get("name")
		r.Logger.Resolver("find unmet parent=%s obj=", parent, objectName)
		r.Logger.ResolverValue(debugEdges(n.Dependencies))
	}
	found := findDep(n, name)
	if r.Logger != nil && r.Logger.ResolverEnabled {
		foundName := jsvalue.Null()
		if found != nil {
			foundName, _ = found.Manifest.Get("name")
		}
		r.Logger.Resolver("finding dep %j", name, foundName)
	}
	if found == nil {
		if r.Logger != nil && r.Logger.ResolverEnabled {
			nodeName, _ := n.Manifest.Get("name")
			r.Logger.Resolver("unmet dep! %s %s@%s", nodeName, name, e.Range)
		}
		return e
	}
	if npmsemver.ValidRange(e.Range.Text) && !satisfies(found, e.Range.Text) {
		found.Invalid = true
		v, _ := found.Manifest.Get("version")
		if r.Options.Log != nil {
			r.Options.Log("unmet dependency", fmt.Sprintf("%s requires %s@'%s' but will load\n%s,\nwhich is version %s", n.Path, name, e.Range.Text, found.Path, v.Text))
		}
	}
	e.Node = found
	e.Range = jsvalue.Undefined()
	n.Dependencies = putEdge(n.Dependencies, e)
	return e
}
func (r *Resolver) ResolvePeers(n *Node) {
	for _, peer := range n.PeerDependencies {
		var e Edge
		if n.Parent == nil {
			e = findEdge(n.Dependencies, peer.Name)
		} else {
			for p := n.Parent; p != nil; {
				e = findEdge(p.Dependencies, peer.Name)
				if e.Node != nil || jsvalue.Truthy(e.Range) {
					break
				}
				if p.Link != "" {
					break
				}
				p = p.Parent
			}
		}
		if e.Node == nil && !jsvalue.Truthy(e.Range) {
			n.Dependencies = putEdge(n.Dependencies, Edge{Name: peer.Name, Range: peer.Range})
		} else if e.Node != nil && !satisfies(e.Node, peer.Range.Text) {
			e.Node.PeerInvalid = true
		}
	}
}
