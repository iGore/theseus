package installed

import "theseus/license-checker/internal/jsvalue"

// debugEdges constructs an inspectable graph while retaining node identity.
func debugEdges(edges []Edge) jsvalue.Value {
	nodes := map[*Node]*jsvalue.Object{}
	var nodeValue func(*Node) jsvalue.Value
	var edgeValue func([]Edge) jsvalue.Value
	edgeValue = func(es []Edge) jsvalue.Value {
		obj := jsvalue.NewObject()
		for _, e := range es {
			v := e.Range
			if e.Node != nil {
				v = nodeValue(e.Node)
			}
			obj.Set(e.Name, v)
		}
		return jsvalue.ObjectValue(obj)
	}
	nodeValue = func(n *Node) jsvalue.Value {
		if obj := nodes[n]; obj != nil {
			return jsvalue.ObjectValue(obj)
		}
		obj := jsvalue.NewObject()
		nodes[n] = obj
		if n.Manifest != nil {
			for _, k := range n.Manifest.Keys() {
				v, _ := n.Manifest.Get(k)
				obj.Set(k, v)
			}
		}
		obj.Set("dependencies", edgeValue(n.Dependencies))
		obj.Set("realName", jsvalue.String(n.RealName))
		obj.Set("path", jsvalue.String(n.Path))
		if n.Parent != nil {
			obj.Set("parent", nodeValue(n.Parent))
		}
		return jsvalue.ObjectValue(obj)
	}
	return edgeValue(edges)
}
