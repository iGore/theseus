package jsvalue

import (
	"sort"
	"strconv"
)

type Object struct {
	keys          []string
	values        map[string]Value
	hidden        map[string]Value
	prototype     *Object
	nullPrototype bool
}

func (o *Object) SetHidden(key string, value Value) {
	if o.hidden == nil {
		o.hidden = make(map[string]Value)
	}
	o.hidden[key] = value
}

func NewObject() *Object {
	return &Object{values: make(map[string]Value)}
}

func (o *Object) DefineOwn(key string, v Value) {
	if _, ok := o.values[key]; !ok {
		o.keys = append(o.keys, key)
	}
	o.values[key] = v
}

func (o *Object) Set(key string, v Value) {
	if key == "__proto__" {
		if v.Kind == Null {
			o.prototype = nil
			o.nullPrototype = true
		}
		if p, ok := v.Data.(*Object); ok && p != nil {
			o.prototype = p
			o.nullPrototype = false
		}
		return
	}
	if _, ok := o.values[key]; !ok {
		o.keys = append(o.keys, key)
	}
	o.values[key] = v
}

func (o *Object) Get(key string) (Value, bool) {
	if v, ok := o.values[key]; ok {
		return v, true
	}
	if v, ok := o.hidden[key]; ok {
		return v, true
	}
	if o.prototype != nil {
		return o.prototype.Get(key)
	}
	if !o.nullPrototype {
		switch key {
		case "__proto__":
			return NewValue(o), true
		case "constructor", "toString", "valueOf", "hasOwnProperty", "isPrototypeOf", "propertyIsEnumerable", "toLocaleString", "__defineGetter__", "__defineSetter__", "__lookupGetter__", "__lookupSetter__":
			return NewValue(struct{}{}), true
		}
	}
	return Undefined, false
}

func (o *Object) Delete(key string) {
	delete(o.hidden, key)
	if _, ok := o.values[key]; !ok {
		return
	}
	delete(o.values, key)
	for i, k := range o.keys {
		if k == key {
			o.keys = append(o.keys[:i], o.keys[i+1:]...)
			return
		}
	}
}

func (o *Object) OwnKeys() []string {
	indices := make([]string, 0)
	other := make([]string, 0)
	for _, k := range o.keys {
		n, err := strconv.ParseUint(k, 10, 32)
		if err == nil && n < 4294967295 && strconv.FormatUint(n, 10) == k {
			indices = append(indices, k)
		} else {
			other = append(other, k)
		}
	}
	sort.Slice(indices, func(i, j int) bool {
		a, _ := strconv.ParseUint(indices[i], 10, 32)
		b, _ := strconv.ParseUint(indices[j], 10, 32)
		return a < b
	})
	return append(indices, other...)
}
