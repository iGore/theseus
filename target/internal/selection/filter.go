package selection

import (
	"errors"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
	"theseus/license-checker/internal/spdx"
)

func MatchExcludedMember(member jsvalue.Value, exclusions Exclusions, engine *spdx.Engine) (matched, unknown bool, err error) {
	unknown, err = contains(member, "UNKNOWN")
	if err != nil || unknown {
		return false, unknown, err
	}
	star, err := contains(member, "*")
	if err != nil {
		return false, false, err
	}
	if member.Kind != jsvalue.String {
		return false, false, errors.New("Invalid argument. Expected non-empty string.")
	}
	s := member.Data.(string)
	if star && len(s) > 0 {
		s = s[:len(s)-1]
	}
	s = TransformBSD(s)
	for _, invalid := range exclusions.Invalid {
		if s == invalid {
			return true, false, nil
		}
	}
	fixed, ok, err := engine.Correct(s, true)
	if err != nil || !ok {
		return false, false, err
	}
	matched, err = engine.Satisfies(fixed, exclusions.Expression)
	return matched, false, err
}

func FilterLicenses(table *records.Table, exclusions Exclusions, engine *spdx.Engine) (*records.Table, error) {
	out := records.NewTable()
	for _, r := range table.Records {
		v := jsvalue.Undefined
		for _, f := range r.Fields {
			if f.Key == "licenses" {
				v = jsvalue.NewValue(f.Value)
				break
			}
		}
		if !jsvalue.Truthy(v) {
			out.Set(r)
			continue
		}
		members := []jsvalue.Value{v}
		if v.Kind == jsvalue.Array {
			members = v.Data.([]jsvalue.Value)
		}
		matched := false
		for _, m := range members {
			mch, unknown, err := MatchExcludedMember(m, exclusions, engine)
			if err != nil {
				return nil, err
			}
			if unknown {
				out.Set(r)
			}
			if mch {
				matched = true
			}
		}
		if !matched {
			out.Set(r)
		}
	}
	return out, nil
}
