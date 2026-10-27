package model

import (
	"sort"
	"strconv"
)

// Object is ordered own data plus an ordinary prototype. Zero value is usable.
// Bags are single-invocation owned, not safe for concurrent mutation.
type Object struct {
	values        map[string]Value
	order         []string
	prototype     *Object
	intrinsic     bool
	nullPrototype bool
}

func NewObject() *Object { return &Object{values: make(map[string]Value)} }
func (o *Object) Set(key string, v Value) {
	if o.values == nil {
		o.values = make(map[string]Value)
	}
	if _, ok := o.values[key]; !ok {
		o.order = append(o.order, key)
	}
	o.values[key] = v
}
func (o *Object) Get(key string) Value { v, _ := o.Lookup(key); return v }
func (o *Object) Lookup(key string) (Value, bool) {
	if o == nil {
		return Undefined(), false
	}
	v, ok := o.values[key]
	return v, ok
}
func (o *Object) Delete(key string) {
	if o == nil {
		return
	}
	if _, ok := o.values[key]; !ok {
		return
	}
	delete(o.values, key)
	for i, k := range o.order {
		if k == key {
			o.order = append(o.order[:i], o.order[i+1:]...)
			return
		}
	}
}
func indexKey(key string) (uint64, bool) {
	n, e := strconv.ParseUint(key, 10, 32)
	return n, e == nil && n < 4294967295 && strconv.FormatUint(n, 10) == key
}
func (o *Object) Keys() []string {
	if o == nil {
		return []string{}
	}
	indices := []string{}
	ordinary := []string{}
	for _, k := range o.order {
		if _, ok := indexKey(k); ok {
			indices = append(indices, k)
		} else {
			ordinary = append(ordinary, k)
		}
	}
	sort.Slice(indices, func(i, j int) bool { a, _ := indexKey(indices[i]); b, _ := indexKey(indices[j]); return a < b })
	return append(indices, ordinary...)
}

// Builtins are shared identity anchors, never mutated by model operations.
var builtinConstructor = NewFunction("Object", "function Object() { [native code] }")
var builtinToString = NewFunction("toString", "function toString() { [native code] }")
var builtinHasOwn = NewFunction("hasOwnProperty", "function hasOwnProperty() { [native code] }")

func (o *Object) OrdinaryGet(key string) Value {
	if o == nil {
		return Undefined()
	}
	for p := o; p != nil; p = p.prototype {
		if v, ok := p.Lookup(key); ok {
			return v
		}
		if p.prototype != nil {
			continue
		}
		if p.nullPrototype && !p.intrinsic {
			return Undefined()
		}
		if key == "__proto__" {
			if o.nullPrototype {
				return Null()
			}
			if o.prototype != nil {
				return ObjectValue(o.prototype)
			}
			return ObjectValue(defaultPrototype)
		}
		return intrinsicProperty(key)
	}
	return Undefined()
}
func intrinsicProperty(key string) Value {
	switch key {
	case "constructor":
		return FunctionValue(builtinConstructor)
	case "toString":
		return FunctionValue(builtinToString)
	case "hasOwnProperty":
		return FunctionValue(builtinHasOwn)
	}
	return Undefined()
}

var defaultPrototype = &Object{nullPrototype: true, intrinsic: true}

// OrdinarySet differs from Set: inherited __proto__ is an accessor, not data.
// Non-object/non-null assignments are ignored; cyclic chains are rejected.
func (o *Object) OrdinarySet(key string, v Value) {
	if _, ok := o.Lookup(key); ok {
		o.Set(key, v)
		return
	}
	accessor := !o.nullPrototype
	if key == "__proto__" {
		for p := o.prototype; p != nil; p = p.prototype {
			if _, ok := p.Lookup(key); ok {
				accessor = false
				break
			}
			if p.nullPrototype && !p.intrinsic {
				accessor = false
				break
			}
		}
	}
	if key == "__proto__" && accessor {
		switch v.kind {
		case NullKind:
			o.prototype = nil
			o.nullPrototype = true
		case ObjectKind:
			for p := v.object; p != nil; p = p.prototype {
				if p == o {
					return
				}
			}
			o.prototype = v.object
			o.nullPrototype = false
		}
		return
	}
	o.Set(key, v)
}
