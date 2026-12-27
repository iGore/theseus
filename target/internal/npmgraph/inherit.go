package npmgraph

func findDep(n *Node, name string) *Node {
	for r := n; r != nil; r = r.Parent {
		if found := r.Children[name]; found != nil {
			return found
		}
		if r.RealName == name {
			return r
		}
		if r.Link != "" {
			break
		}
	}
	return nil
}

func findUnmet(n *Node, name, requirement string, logs ...Logger) *Node {
	found := findDep(n, name)
	if found != nil && validRange(requirement) && !RangeSatisfied(found.Manifest.Version, requirement) {
		found.Invalid = true
		if len(logs) > 0 && logs[0] != nil {
			logs[0].Log("unmet dependency", n.Path+" requires "+name+"@'"+requirement+"' but will load\n"+found.Path+",\nwhich is version "+found.Manifest.Version)
		}
	}
	return found
}

func resolveInheritance(root *Node, logs ...Logger) {
	visited := map[*Node]bool{}
	resolved := map[*Node]bool{}
	var resolve func(*Node)
	resolve = func(n *Node) {
		if n == nil || resolved[n] {
			return
		}
		resolved[n] = true
		for _, k := range n.DependencyOrder {
			if req, ok := n.Unmet[k]; ok {
				if found := findUnmet(n, k, req, logs...); found != nil {
					if n.Children == nil {
						n.Children = make(map[string]*Node)
					}
					n.Children[k] = found
					delete(n.Unmet, k)
				}
			}
		}
		ApplyPeerRequirements(n)
		for _, k := range n.Manifest.PeerOrder {
			if _, missing := n.Unmet[k]; missing {
				n.DependencyOrder = appendKey(n.DependencyOrder, k)
			}
		}
	}
	var visit func(*Node)
	visit = func(n *Node) {
		if n == nil || visited[n] {
			return
		}
		visited[n] = true
		for _, k := range n.DependencyOrder {
			resolve(n.Children[k])
		}
		for _, k := range n.DependencyOrder {
			visit(n.Children[k])
		}
		resolve(n)
	}
	visit(root)
}

func unmarkExtraneous(root *Node, dev bool) {
	var visit func(*Node)
	visit = func(n *Node) {
		if n == nil {
			return
		}
		n.Extraneous = false
		if n.Requirements == nil {
			n.Requirements = make(map[string]string)
		}
		if dev && (n.Root || n.Link != "") {
			for _, k := range n.Manifest.DevOrder {
				n.Requirements[k] = n.Manifest.DevDependencies[k]
				n.RequirementOrder = appendKey(n.RequirementOrder, k)
			}
		}
		for _, k := range n.Manifest.PeerOrder {
			n.Requirements[k] = n.Manifest.PeerDependencies[k]
			n.RequirementOrder = appendKey(n.RequirementOrder, k)
		}
		for _, k := range n.RequirementOrder {
			if child := findDep(n, k); child != nil && child.Extraneous {
				visit(child)
			}
		}
		for _, k := range n.DependencyOrder {
			if _, required := n.AnyRequirements[k]; required {
				if child := findDep(n, k); child != nil && child.Extraneous {
					visit(child)
				}
			}
		}
	}
	visit(root)
}
