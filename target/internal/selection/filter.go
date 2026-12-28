package selection

import (
	"errors"
	"strings"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
	"theseus/license-checker/internal/spdx"
	"unicode/utf16"
)

func matchLicenseElement(v jsvalue.Value, x Exclusions) (unknown, match bool, err error) {
	i, e := jsvalue.IndexOfSelection(v, jsvalue.String("UNKNOWN"))
	if e != nil {
		return false, false, e
	}
	if i >= 0 {
		return true, false, nil
	}
	i, e = jsvalue.IndexOfSelection(v, jsvalue.String("*"))
	if e != nil {
		return false, false, e
	}
	if v.Kind != jsvalue.StringKind {
		return false, false, errors.New("Error: Invalid argument. Expected non-empty string.")
	}
	s := v.Text
	if i >= 0 {
		u := utf16.Encode([]rune(s))
		s = string(utf16.Decode(u[:len(u)-1]))
	}
	s = ExpandBSD(s)
	for _, bad := range x.Invalid {
		if s == bad {
			return false, true, nil
		}
	}
	corrected, ok, e := spdx.Correct(s)
	if e != nil {
		if !strings.HasPrefix(e.Error(), "Error: ") {
			return false, false, errors.New("Error: " + e.Error())
		}
		return false, false, e
	}
	if !ok {
		return false, false, nil
	}
	m, e := spdx.Satisfies(corrected, x.Valid)
	return false, m, e
}
func FilterLicenses(in *records.Set, x Exclusions) (*records.Set, error) {
	out := records.NewSet()
	for _, key := range in.Keys() {
		r, _ := in.Get(key)
		v, _ := r.Get("licenses")
		if !jsvalue.Truthy(v) {
			out.Set(key, r)
			continue
		}
		values := []jsvalue.Value{v}
		if v.Kind == jsvalue.ArrayKind {
			values = v.Array
		}
		unknown, matched := false, false
		for _, element := range values {
			u, m, e := matchLicenseElement(element, x)
			if e != nil {
				return nil, e
			}
			unknown = unknown || u
			matched = matched || m
		}
		if unknown || !matched {
			out.Set(key, r)
		}
	}
	return out, nil
}
