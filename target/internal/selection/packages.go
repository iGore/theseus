package selection

import (
	"slices"
	"strings"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func RestrictPackages(filtered *records.Set, packages, excluded string) *records.Set {
	out := filtered
	if packages != "" {
		out = records.NewSet()
		tokens := strings.Split(packages, ";")
		for _, k := range filtered.Keys() {
			if slices.Contains(tokens, k) {
				v, _ := filtered.Get(k)
				out.Set(k, v)
			}
		}
	}
	if excluded != "" {
		out = records.NewSet()
		tokens := strings.Split(excluded, ";")
		for _, k := range filtered.Keys() {
			if !slices.Contains(tokens, k) {
				v, _ := filtered.Get(k)
				out.Set(k, v)
			}
		}
	}
	return out
}
func DeletePrivate(filtered, restricted *records.Set) *records.Set {
	for _, k := range filtered.Keys() {
		if r, ok := restricted.Get(k); ok {
			p, _ := r.Get("private")
			if jsvalue.Truthy(p) {
				restricted.Delete(k)
			}
		}
	}
	return restricted
}
