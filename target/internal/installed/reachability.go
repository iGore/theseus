package installed

func (r *Resolver) MarkRequired(n *Node, dev bool) {
	seen := map[*Node]bool{}
	var visit func(*Node)
	visit = func(node *Node) {
		if node == nil || seen[node] {
			return
		}
		seen[node] = true
		node.Extraneous = false
		req := append([]Edge{}, node.OriginalDependencies...)
		if dev && (node.Root || node.Link != "") {
			req = append(req, edgesFrom(node.Manifest, "devDependencies")...)
		}
		req = append(req, node.PeerDependencies...)
		if r.Logger != nil && r.Logger.ResolverEnabled {
			id, _ := node.Manifest.Get("_id")
			r.Logger.Resolver("not extraneous", id, debugEdges(req))
		}
		for _, e := range req {
			child := findDep(node, e.Name)
			if child != nil && child.Extraneous {
				visit(child)
			}
		}
	}
	visit(n)
}
