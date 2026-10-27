package model

import "strconv"

// PropertyView is a mutable reference receiver, not a conversion to an object.
// Arrays retain their indexed slots, length, identity and named properties.
type PropertyView interface {
	Get(string) Value
	OrdinaryGet(string) Value
	Lookup(string) (Value, bool)
	Set(string, Value)
	OrdinarySet(string, Value)
	Delete(string)
	Keys() []string
	Value() Value
}

func (o *Object) Value() Value              { return ObjectValue(o) }
func (a *Array) Value() Value               { return ArrayValue(a) }
func (a *Array) Get(k string) Value         { return a.OrdinaryGet(k) }
func (a *Array) OrdinaryGet(k string) Value { v, _ := Property(ArrayValue(a), k); return v }
func (a *Array) Lookup(k string) (Value, bool) {
	if i, ok := indexKey(k); ok {
		if v, present := a.LookupIndex(int(i)); present {
			return v, true
		}
		return a.Properties.Lookup(k)
	}
	if k == "length" {
		return Number(float64(len(a.Elements))), true
	}
	return a.Properties.Lookup(k)
}
func (a *Array) Set(k string, v Value) {
	if i, ok := indexKey(k); ok {
		// The canonical index guard satisfies SetIndex's complete error precondition.
		_ = a.SetIndex(int(i), v)
		return
	}
	a.Properties.OrdinarySet(k, v)
}
func (a *Array) OrdinarySet(k string, v Value) { a.Set(k, v) }
func (a *Array) Delete(k string) {
	if i, ok := indexKey(k); ok {
		a.DeleteIndex(int(i))
		return
	}
	if k != "length" {
		a.Properties.Delete(k)
	}
}
func (a *Array) Keys() []string {
	keys := NewObject()
	for i := range a.Elements {
		if _, ok := a.LookupIndex(i); ok {
			keys.Set(strconv.Itoa(i), Undefined())
		}
	}
	for _, k := range a.Properties.Keys() {
		if k != "length" {
			keys.Set(k, Undefined())
		}
	}
	return keys.Keys()
}

// ManifestView retains the reference type. Primitives have no persistent view.
func ManifestView(v Value) PropertyView {
	switch v.Kind() {
	case ObjectKind:
		return v.Object()
	case ArrayKind:
		return v.Array()
	}
	return nil
}

// EnumerableKeys implements for-in for the documentary resolver's object copy.
// Intrinsic prototype methods are nonenumerable; shadowed names appear once.
func (o *Object) EnumerableKeys() []string {
	var keys []string
	seen := map[string]bool{}
	for p := o; p != nil; p = p.prototype {
		for _, k := range p.Keys() {
			if !seen[k] {
				seen[k] = true
				keys = append(keys, k)
			}
		}
	}
	return keys
}
