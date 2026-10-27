package policy

import (
	"strings"
	"theseus.local/licensechecker/model"
)

const bsd = "(0BSD OR BSD-2-Clause OR BSD-3-Clause OR BSD-4-Clause)"

// KeepUnknown runs immediately after the corresponding record normalization.
func (s *Selector) KeepUnknown(record *model.Object, flag model.Value) (bool, error) {
	if !model.Truthy(flag) {
		return true, nil
	}
	v := record.OrdinaryGet("licenses")
	i, err := model.IndexOf(v, model.String("*"))
	if err != nil {
		return false, err
	}
	if i >= 0 {
		return true, nil
	}
	i, err = model.IndexOf(v, model.String("UNKNOWN"))
	return i >= 0, err
}
func has(items []string, s string) bool {
	for _, x := range items {
		if x == s {
			return true
		}
	}
	return false
}

// ApplyRestrictions partitions prepared tokens only now, after the coordinator's
// empty check. It never receives or rewrites the pending resolver error.
func (s *Selector) ApplyRestrictions(sorted *model.Object, p PreparedExclude, o PolicyOptions) (*model.Object, error) {
	filtered := sorted
	if p.Enabled {
		tokens := append([]string(nil), p.Tokens...)
		for i, x := range tokens {
			if x == "BSD" {
				tokens[i] = bsd
			}
		}
		valid, invalid := []string{}, []string{}
		for _, x := range tokens {
			c, err := s.spdx.Correct(model.String(x))
			if err != nil {
				return nil, err
			}
			if model.StrictEqual(c, model.String(x)) {
				valid = append(valid, x)
			}
		}
		for _, x := range tokens {
			c, err := s.spdx.Correct(model.String(x))
			if err != nil {
				return nil, err
			}
			if !model.StrictEqual(c, model.String(x)) {
				invalid = append(invalid, x)
			}
		}
		excluder := "( " + strings.Join(valid, " OR ") + " )"
		filtered = model.NewObject()
		for _, k := range sorted.Keys() {
			record := sorted.Get(k)
			v, err := model.Property(record, "licenses")
			if err != nil {
				return nil, err
			}
			if !model.Truthy(v) {
				filtered.Set(k, record)
				continue
			}
			values := []model.Value{v}
			if v.Kind() == model.ArrayKind {
				values = nil
				for i := range v.Array().Elements {
					if x, ok := v.Array().LookupIndex(i); ok {
						values = append(values, x)
					}
				}
			}
			matched := false
			for _, license := range values {
				i, err := model.IndexOf(license, model.String("UNKNOWN"))
				if err != nil {
					return nil, err
				}
				if i >= 0 {
					filtered.Set(k, record)
					continue
				}
				i, err = model.IndexOf(license, model.String("*"))
				if err != nil {
					return nil, err
				}
				if i >= 0 {
					if license.Kind() != model.StringKind {
						return nil, typeError("substring")
					}
					text := license.JSString()
					license = model.StringValue(text.Substring(0, text.Len()-1))
				}
				if model.StrictEqual(license, model.String("BSD")) {
					license = model.String(bsd)
				}
				exact := false
				for _, x := range invalid {
					exact = exact || model.StrictEqual(license, model.String(x))
				}
				if exact {
					matched = true
					continue
				}
				c, err := s.spdx.Correct(license)
				if err != nil {
					return nil, err
				}
				if model.Truthy(c) {
					c, err = s.spdx.Correct(license)
					if err != nil {
						return nil, err
					}
					yes, err := s.spdx.Satisfies(c.String(), excluder)
					if err != nil {
						return nil, err
					}
					matched = matched || yes
				}
			}
			if !matched {
				filtered.Set(k, record)
			}
		}
	}
	restricted := filtered
	if model.Truthy(o.Packages) {
		list, err := split(o.Packages, ";")
		if err != nil {
			return nil, err
		}
		restricted = model.NewObject()
		for _, k := range filtered.Keys() {
			if has(list, k) {
				restricted.Set(k, filtered.Get(k))
			}
		}
	}
	if model.Truthy(o.ExcludePackages) {
		list, err := split(o.ExcludePackages, ";")
		if err != nil {
			return nil, err
		}
		restricted = model.NewObject()
		for _, k := range filtered.Keys() {
			if !has(list, k) {
				restricted.Set(k, filtered.Get(k))
			}
		}
	}
	if model.Truthy(o.ExcludePrivatePackages) {
		for _, k := range filtered.Keys() {
			v, err := model.Property(filtered.Get(k), "private")
			if err != nil {
				return nil, err
			}
			if model.Truthy(v) {
				restricted.Delete(k)
			}
		}
	}
	return restricted, nil
}
