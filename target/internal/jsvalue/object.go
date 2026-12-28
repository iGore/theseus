package jsvalue

import (
	"sort"
	"strconv"
)

func NewObject() *Object { return &Object{} }
func (o *Object) Set(key string, value Value) {
	for i := range o.entries {
		if o.entries[i].key == key {
			o.entries[i].value = value
			return
		}
	}
	o.entries = append(o.entries, entry{key, value})
}
func (o *Object) SetHidden(key string, value Value) {
	if o.hidden == nil {
		o.hidden = make(map[string]Value)
	}
	o.hidden[key] = value
}
func (o *Object) Get(key string) (Value, bool) {
	for _, e := range o.entries {
		if e.key == key {
			return e.value, true
		}
	}
	if v, ok := o.hidden[key]; ok {
		return v, true
	}
	if o.prototype != nil {
		return o.prototype.Get(key)
	}
	return Undefined(), false
}
func (o *Object) Delete(key string) {
	delete(o.hidden, key)
	for i, e := range o.entries {
		if e.key == key {
			o.entries = append(o.entries[:i], o.entries[i+1:]...)
			return
		}
	}
}

func (o *Object) Keys() []string {
	type index struct {
		key string
		n   uint64
	}
	var indexes []index
	var others []string
	for _, e := range o.entries {
		n, err := strconv.ParseUint(e.key, 10, 32)
		if err == nil && n < 4294967295 && strconv.FormatUint(n, 10) == e.key {
			indexes = append(indexes, index{e.key, n})
		} else {
			others = append(others, e.key)
		}
	}
	sort.Slice(indexes, func(i, j int) bool { return indexes[i].n < indexes[j].n })
	keys := make([]string, 0, len(o.entries))
	for _, i := range indexes {
		keys = append(keys, i.key)
	}
	return append(keys, others...)
}
