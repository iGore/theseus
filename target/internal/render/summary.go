package render

import (
	"math"
	"sort"
	"theseus.local/licensechecker/model"
)

// AsSummary executes ordinary-object increments, stable count sort and reinsertion.
func AsSummary(records *model.Object) (string, error) {
	counts := model.NewObject()
	for _, k := range records.Keys() {
		v, e := model.Property(records.Get(k), "licenses")
		if e != nil {
			return "", e
		}
		if !model.Truthy(v) {
			continue
		}
		s, e := model.ToJSString(v)
		if e != nil {
			return "", e
		}
		key := model.KeyString(s)
		n := counts.OrdinaryGet(key)
		if !model.Truthy(n) {
			n = model.Number(0)
		}
		num := math.NaN()
		// This object is created above and only receives numeric increments.
		// A truthy nonnumber can therefore only be an inherited intrinsic
		// function or Object.prototype (__proto__); both convert to NaN. This
		// is the complete reachable increment domain, not a general ToNumber.
		if n.Kind() == model.NumberKind {
			num = n.Number()
		}
		counts.OrdinarySet(key, model.Number(num+1))
	}
	keys := counts.Keys()
	sort.SliceStable(keys, func(i, j int) bool { return counts.Get(keys[j]).Number()-counts.Get(keys[i]).Number() < 0 })
	out := model.NewObject()
	for _, k := range keys {
		out.OrdinarySet(k, counts.Get(k))
	}
	return AsTree(out)
}
