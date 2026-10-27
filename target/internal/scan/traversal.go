package scan

import (
	"context"
	"sort"
	"theseus.local/licensechecker/model"
)

func identity(n *model.Node) (string, error) {
	a, e := model.ToString(n.Manifest.OrdinaryGet("name"))
	if e != nil {
		return "", e
	}
	b, e := model.ToString(n.Manifest.OrdinaryGet("version"))
	return a + "@" + b, e
}

// Flatten is current-first, first-identity-wins traversal. The bag and property
// views remain shared. Missing identity is removed only after its descendants.
func Flatten(ctx context.Context, root *model.Node, o *model.Object, d Deriver) (*model.Object, error) {
	out := model.NewObject()
	opts := DerivationOptions(o, root)
	var visit func(*model.Node) error
	visit = func(n *model.Node) error {
		if e := ctx.Err(); e != nil {
			return e
		}
		if n == nil {
			n = model.NewNode(nil)
		}
		key, e := identity(n)
		if e != nil {
			return e
		}
		if model.Truthy(out.OrdinaryGet(key)) {
			return nil
		}
		extra := model.Truthy(n.Manifest.OrdinaryGet("extraneous"))
		isroot := model.Truthy(n.Manifest.OrdinaryGet("root"))
		if model.Truthy(o.Get("production")) && extra || model.Truthy(o.Get("development")) && !extra && !isroot {
			return nil
		}
		r := model.NewObject()
		r.Set("licenses", model.String("UNKNOWN"))
		if model.Truthy(n.Manifest.Get("private")) {
			r.Set("private", model.Bool(true))
		}
		out.OrdinarySet(key, model.ObjectValue(r))
		derived, e := d.Derive(ctx, n, opts)
		if e != nil {
			return e
		}
		out.OrdinarySet(key, model.ObjectValue(derived))
		edges := model.NewObject()
		for _, edge := range n.Edges {
			edges.Set(edge.Name, model.Undefined())
		}
		for _, k := range edges.Keys() {
			edge, _ := n.Dependency(k)
			if e := visit(edge.Node); e != nil {
				return e
			}
		}
		if !model.Truthy(n.Manifest.OrdinaryGet("name")) || !model.Truthy(n.Manifest.OrdinaryGet("version")) {
			out.Delete(key)
		}
		return nil
	}
	e := visit(root)
	return out, e
}

// SortedKeys is the UTF-16 lexical handoff, not locale/byte/version ordering.
func SortedKeys(o *model.Object) []string {
	keys := o.Keys()
	sort.SliceStable(keys, func(i, j int) bool { return model.JSCompare(keys[i], keys[j]) < 0 })
	return keys
}
