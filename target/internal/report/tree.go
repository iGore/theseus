package report

import (
	"errors"
	"strconv"
	"strings"
	"theseus/license-checker/internal/jsvalue"
)

// Traversal ported from treeify 1.1.0, Luke Plaster.
func AsTree(v jsvalue.Value) (string, error) {
	var b strings.Builder
	var walk func(string, jsvalue.Value, bool, []treeState) error
	walk = func(key string, v jsvalue.Value, last bool, states []treeState) error {
		circ := false
		for _, s := range states {
			if v.Kind == jsvalue.ObjectKind && v.Object != nil && s.value.Kind == jsvalue.ObjectKind && s.value.Object == v.Object {
				circ = true
			}
			if v.Kind == jsvalue.ArrayKind && len(v.Array) > 0 && s.value.Kind == jsvalue.ArrayKind && len(s.value.Array) > 0 && &v.Array[0] == &s.value.Array[0] {
				circ = true
			}
		}
		if len(states) > 0 {
			for i, s := range states {
				if i > 0 {
					if s.last {
						b.WriteString("   ")
					} else {
						b.WriteString("│  ")
					}
				}
			}
			if last {
				b.WriteString("└")
			} else {
				b.WriteString("├")
			}
			if key == "" {
				b.WriteString("──┐")
			} else {
				b.WriteString("─ ")
			}
			b.WriteString(key)
			if v.Kind != jsvalue.ObjectKind && v.Kind != jsvalue.ArrayKind && v.Kind != jsvalue.NullKind && v.Kind != jsvalue.ErrorKind {
				b.WriteString(": ")
				b.WriteString(jsvalue.ToString(v))
			}
			if circ {
				b.WriteString(" (circular ref.)")
			}
			b.WriteByte('\n')
		}
		if circ {
			return nil
		}
		next := append(append([]treeState{}, states...), treeState{v, last})
		if v.Kind == jsvalue.ObjectKind || v.Kind == jsvalue.ErrorKind {
			if v.Object == nil {
				return nil
			}
			keys := v.Object.Keys()
			if len(keys) > 0 {
				if x, ok := v.Object.Get("hasOwnProperty"); ok && x.Kind != jsvalue.FunctionKind {
					return errors.New("TypeError: obj.hasOwnProperty is not a function")
				}
			}
			for i, k := range keys {
				x, _ := v.Object.Get(k)
				if e := walk(k, x, i == len(keys)-1, next); e != nil {
					return e
				}
			}
		} else if v.Kind == jsvalue.ArrayKind {
			for i, x := range v.Array {
				if e := walk(strconv.Itoa(i), x, i == len(v.Array)-1, next); e != nil {
					return e
				}
			}
		}
		return nil
	}
	e := walk(".", v, false, nil)
	return b.String(), e
}

type treeState struct {
	value jsvalue.Value
	last  bool
}
