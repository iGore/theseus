package npmgraph

// ApplyPeerRequirements records missing peers and the peer requirement snapshot.
func ApplyPeerRequirements(node *Node) {
	if node.Unmet == nil {
		node.Unmet = make(map[string]string)
	}
	if node.Requirements == nil {
		node.Requirements = make(map[string]string)
	}
	for name, req := range node.Manifest.PeerDependencies {
		var found *Node
		if node.Parent == nil {
			found = node.Children[name]
		} else {
			for p := node.Parent; p != nil && found == nil; p = p.Parent {
				found = p.Children[name]
				if p.Link != "" {
					break
				}
			}
		}
		if found == nil {
			node.Unmet[name] = req
		} else if !RangeSatisfied(found.Manifest.Version, req) {
			found.PeerInvalid = true
		}
		node.Requirements[name] = req
	}
}
