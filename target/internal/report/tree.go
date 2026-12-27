package report

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

// TreeObject represents an ordered object or array and its observable own-property predicate.
type TreeObject struct {
	Properties []TreeProperty
	Prototype  *TreeObject
	// NullPrototype models an object without a built-in hasOwnProperty.
	NullPrototype bool
	// OwnProperty, when supplied, models a callable overridden predicate.
	OwnProperty func(string) bool
	// DateText causes a Date object to be shown as a scalar while retaining children.
	DateText *string
}
type TreeProperty struct {
	Key   string
	Value any
}
type Undefined struct{}

// TreeFunction is an already stringified JS function, which is not traversed.
type TreeFunction string
type TreeSymbol struct{}

func treePrefix(key string, last bool) string {
	p := "├"
	if last {
		p = "└"
	}
	if key == "" {
		return p + "──┐"
	}
	return p + "─ " + key
}
func arrayIndex(key string) (uint64, bool) {
	n, err := strconv.ParseUint(key, 10, 32)
	return n, err == nil && n < math.MaxUint32 && strconv.FormatUint(n, 10) == key
}
func treeKeys(obj *TreeObject) ([]TreeProperty, error) {
	// Enumeration visits indexed properties first, followed by ordinary properties.
	props := append([]TreeProperty(nil), obj.Properties...)
	sort.SliceStable(props, func(i, j int) bool {
		a, ai := arrayIndex(props[i].Key)
		b, bi := arrayIndex(props[j].Key)
		if ai && bi {
			return a < b
		}
		return ai && !bi
	})
	candidates := append([]TreeProperty(nil), props...)
	seen := map[string]bool{}
	for _, p := range props {
		seen[p.Key] = true
	}
	for proto := obj.Prototype; proto != nil; proto = proto.Prototype {
		inherited := append([]TreeProperty(nil), proto.Properties...)
		sort.SliceStable(inherited, func(i, j int) bool {
			a, ai := arrayIndex(inherited[i].Key)
			b, bi := arrayIndex(inherited[j].Key)
			if ai && bi {
				return a < b
			}
			return ai && !bi
		})
		for _, p := range inherited {
			if !seen[p.Key] {
				candidates = append(candidates, p)
				seen[p.Key] = true
			}
		}
	}
	if len(candidates) == 0 {
		return nil, nil
	}
	if obj.OwnProperty == nil {
		if obj.NullPrototype {
			return nil, errors.New("TypeError: obj.hasOwnProperty is not a function")
		}
		for p := obj; p != nil; p = p.Prototype {
			for _, prop := range p.Properties {
				if prop.Key == "hasOwnProperty" {
					return nil, errors.New("TypeError: obj.hasOwnProperty is not a function")
				}
			}
		}
	}
	keys := make([]TreeProperty, 0, len(props))
	for _, p := range candidates {
		own := false
		for _, prop := range props {
			if prop.Key == p.Key {
				own = true
				break
			}
		}
		if (obj.OwnProperty == nil && own) || (obj.OwnProperty != nil && obj.OwnProperty(p.Key)) {
			keys = append(keys, p)
		}
	}
	return keys, nil
}
func treeString(v any) (string, error) {
	switch x := v.(type) {
	case string:
		return x, nil
	case bool:
		return strconv.FormatBool(x), nil
	case Undefined:
		return "undefined", nil
	case TreeFunction:
		return string(x), nil
	case TreeSymbol:
		return "", errors.New("TypeError: Cannot convert a Symbol value to a string")
	case float64:
		return jsvalue.ToString(jsvalue.NewValue(x)), nil
	case jsvalue.Value:
		return jsvalue.ToString(x), nil
	default:
		return fmt.Sprint(x), nil
	}
}

type treeState struct {
	value any
	last  bool
}

// Tree is treeify's showValues=true traversal for ordered values.
func Tree(value any) (string, error) {
	if arr, ok := value.([]any); ok {
		root := &TreeObject{}
		for i, item := range arr {
			root.Properties = append(root.Properties, TreeProperty{strconv.Itoa(i), item})
		}
		value = root
	}
	var b strings.Builder
	var grow func(string, any, bool, []treeState) error
	grow = func(key string, root any, last bool, states []treeState) error {
		circular := false
		if len(states) > 0 {
			for i, state := range states {
				if i > 0 {
					if state.last {
						b.WriteString("   ")
					} else {
						b.WriteString("│  ")
					}
				}
				a, aok := state.value.(*TreeObject)
				r, rok := root.(*TreeObject)
				if aok && rok && a == r {
					circular = true
				}
			}
			b.WriteString(treePrefix(key, last))
			if obj, ok := root.(*TreeObject); ok {
				if obj.DateText != nil {
					b.WriteString(": ")
					b.WriteString(*obj.DateText)
				}
			} else if root != nil {
				text, err := treeString(root)
				if err != nil {
					return err
				}
				b.WriteString(": ")
				b.WriteString(text)
			}
			if circular {
				b.WriteString(" (circular ref.)")
			}
			b.WriteByte('\n')
		}
		if obj, ok := root.(*TreeObject); ok && !circular {
			keys, err := treeKeys(obj)
			if err != nil {
				return err
			}
			next := append(append([]treeState(nil), states...), treeState{root, last})
			for i, p := range keys {
				if err := grow(p.Key, p.Value, i == len(keys)-1, next); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := grow(".", value, false, nil); err != nil {
		return "", err
	}
	return b.String(), nil
}
func RenderRoot(r records.Record) string {
	fields := make([]TreeProperty, 0, len(r.Fields))
	for _, f := range r.Fields {
		fields = append(fields, TreeProperty{f.Key, f.Value})
	}
	out, _ := Tree(&TreeObject{Properties: []TreeProperty{{r.ID, &TreeObject{Properties: fields}}}})
	return out
}

func RenderRecords(rs []records.Record) (string, error) {
	root := &TreeObject{}
	objects := map[*jsvalue.Object]*TreeObject{}
	arrays := map[*jsvalue.SparseArray]*TreeObject{}
	var adapt func(any) any
	adapt = func(v any) any {
		if j, ok := v.(jsvalue.Value); ok {
			switch j.Kind {
			case jsvalue.UndefinedKind:
				return Undefined{}
			case jsvalue.Null:
				return nil
			default:
				return adapt(j.Data)
			}
		}
		switch x := v.(type) {
		case *jsvalue.Object:
			if seen := objects[x]; seen != nil {
				return seen
			}
			o := &TreeObject{}
			objects[x] = o
			for _, k := range x.OwnKeys() {
				value, _ := x.Get(k)
				o.Properties = append(o.Properties, TreeProperty{k, adapt(value)})
			}
			return o
		case *jsvalue.SparseArray:
			if seen := arrays[x]; seen != nil {
				return seen
			}
			o := &TreeObject{}
			arrays[x] = o
			for i := 0; i < x.Length; i++ {
				if item, ok := x.Elements[i]; ok {
					o.Properties = append(o.Properties, TreeProperty{strconv.Itoa(i), adapt(item)})
				}
			}
			if x.Properties != nil {
				for _, k := range x.Properties.OwnKeys() {
					value, _ := x.Properties.Get(k)
					o.Properties = append(o.Properties, TreeProperty{k, adapt(value)})
				}
			}
			return o
		case []jsvalue.Value:
			o := &TreeObject{}
			for i, item := range x {
				o.Properties = append(o.Properties, TreeProperty{strconv.Itoa(i), adapt(item)})
			}
			return o
		case []any:
			o := &TreeObject{}
			for i, item := range x {
				o.Properties = append(o.Properties, TreeProperty{strconv.Itoa(i), adapt(item)})
			}
			return o
		default:
			return v
		}
	}
	for _, r := range rs {
		fields := &TreeObject{}
		for _, f := range r.Fields {
			fields.Properties = append(fields.Properties, TreeProperty{f.Key, adapt(f.Value)})
		}
		root.Properties = append(root.Properties, TreeProperty{r.ID, fields})
	}
	return Tree(root)
}
