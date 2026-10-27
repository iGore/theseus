package render

import (
	"strings"
	"theseus.local/licensechecker/model"
)

// AsTree ports treeify 1.1.0's value-showing, non-function-hiding traversal.
func AsTree(records *model.Object) (string, error) { return Tree(model.ObjectValue(records)) }

// Tree accepts any model value, retaining reference identity and blank keys.
// Functions are shown as values, not descended into (typeof function != object).
func Tree(root model.Value) (string, error) {
	var b strings.Builder
	var walk func(string, model.Value, bool, []bool, []model.Value) error
	walk = func(key string, v model.Value, last bool, states []bool, ancestors []model.Value) error {
		circular := false
		for _, a := range ancestors {
			if reference(v) && model.StrictEqual(a, v) {
				circular = true
				break
			}
		}
		if len(states) > 0 {
			for _, s := range states[1:] {
				if s {
					b.WriteString("   ")
				} else {
					b.WriteString("│  ")
				}
			}
			if last {
				b.WriteString("└")
			} else {
				b.WriteString("├")
			}
			if key != "" {
				b.WriteString("─ ")
			} else {
				b.WriteString("──┐")
			}
			b.WriteString(keyText(key))
			if v.Kind() != model.ObjectKind && v.Kind() != model.ArrayKind && v.Kind() != model.NullKind && v.Kind() != model.ErrorKind {
				s, e := text(v)
				if e != nil {
					return e
				}
				b.WriteString(": ")
				b.WriteString(s)
			}
			if circular {
				b.WriteString(" (circular ref.)")
			}
			b.WriteByte('\n')
		}
		if circular || v.Kind() == model.NullKind || (v.Kind() != model.ObjectKind && v.Kind() != model.ArrayKind && v.Kind() != model.ErrorKind) {
			return nil
		}
		keys, e := model.OwnKeys(v)
		if e != nil {
			return e
		}
		states = append(append([]bool(nil), states...), last)
		ancestors = append(append([]model.Value(nil), ancestors...), v)
		for i, k := range keys {
			x, e := model.Property(v, k)
			if e != nil {
				return e
			}
			if e = walk(k, x, i == len(keys)-1, states, ancestors); e != nil {
				return e
			}
		}
		return nil
	}
	if e := walk(".", root, false, nil, nil); e != nil {
		return "", e
	}
	return b.String(), nil
}
