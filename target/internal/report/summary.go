package report

import (
	"fmt"
	"math"
	"sort"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func CountLicenses(table *records.Table) (*jsvalue.Object, error) {
	if table == nil {
		return nil, fmt.Errorf("TypeError: Cannot convert undefined or null to object")
	}
	counts := jsvalue.NewObject()
	for _, r := range table.Records {
		if r.IsNull {
			return nil, fmt.Errorf("TypeError: Cannot read properties of null (reading 'licenses')")
		}
		v := recordValue(r, "licenses")
		if !jsvalue.Truthy(v) {
			continue
		}
		if _, ok := v.Data.(TreeSymbol); ok {
			continue
		}
		key, err := concatValue(v)
		if err != nil {
			return nil, err
		}
		if key == "__proto__" {
			continue
		}
		old, _ := counts.Get(key)
		n := float64(0)
		if jsvalue.Truthy(old) {
			if old.Kind == jsvalue.Number {
				n = old.Data.(float64)
			} else {
				n = math.NaN()
			}
		}
		counts.Set(key, jsvalue.NewValue(n+1))
	}
	return counts, nil
}

func SortCounts(counts *jsvalue.Object) *jsvalue.Object {
	keys := counts.OwnKeys()
	sort.SliceStable(keys, func(i, j int) bool {
		a, _ := counts.Get(keys[i])
		b, _ := counts.Get(keys[j])
		return b.Data.(float64)-a.Data.(float64) < 0
	})
	out := jsvalue.NewObject()
	for _, key := range keys {
		v, _ := counts.Get(key)
		out.Set(key, v)
	}
	return out
}

func AsSummary(table *records.Table) (string, error) {
	counts, err := CountLicenses(table)
	if err != nil {
		return "", err
	}
	counts = SortCounts(counts)
	tree := &TreeObject{}
	for _, key := range counts.OwnKeys() {
		v, _ := counts.Get(key)
		tree.Properties = append(tree.Properties, TreeProperty{key, v.Data})
	}
	return Tree(tree)
}
