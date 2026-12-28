package report

import (
	"sort"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func CountLicenses(rows *records.Set) *jsvalue.Object {
	counts := jsvalue.NewObject()
	for _, key := range rows.Keys() {
		o, _ := rows.Get(key)
		v, _ := o.Get("licenses")
		if !jsvalue.Truthy(v) {
			continue
		}
		k := jsvalue.ToString(v)
		n, _ := counts.Get(k)
		counts.Set(k, jsvalue.Number(n.Number+1))
	}
	keys := counts.Keys()
	sort.SliceStable(keys, func(i, j int) bool {
		a, _ := counts.Get(keys[i])
		b, _ := counts.Get(keys[j])
		return a.Number > b.Number
	})
	out := jsvalue.NewObject()
	for _, k := range keys {
		v, _ := counts.Get(k)
		out.Set(k, v)
	}
	return out
}
func AsSummary(rows *records.Set) (string, error) {
	return AsTree(jsvalue.ObjectValue(CountLicenses(rows)))
}
