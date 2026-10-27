package policy

import (
	"strings"
	"theseus.local/licensechecker/internal/diagnostic"
	"theseus.local/licensechecker/model"
)

func split(v model.Value, separator string) ([]string, error) {
	if v.Kind() != model.StringKind {
		return nil, typeError("split")
	}
	return strings.Split(v.String(), separator), nil
}

// PreparePolicies runs before resolution; callable failOn overrides onlyAllow.
func (s *Selector) PreparePolicies(o *model.Object) (PreparedPolicies, error) {
	p := PreparedPolicies{}
	v := o.OrdinaryGet("onlyAllow")
	fail := model.Truthy(o.OrdinaryGet("failOn"))
	if fail {
		v = o.OrdinaryGet("failOn")
	}
	if !model.Truthy(v) {
		return p, nil
	}
	items, err := split(v, ";")
	if err != nil {
		return p, err
	}
	list := []string{}
	for _, x := range items {
		x = model.NewJSString(x).Trim().String()
		if x != "" {
			list = append(list, x)
		}
	}
	if fail {
		p.FailOn = list
	} else {
		p.OnlyAllow = list
	}
	return p, nil
}

// Preflight is CLI-only and must follow early help/version handling.
func (s *Selector) Preflight(o *model.Object) error {
	f, a := o.OrdinaryGet("failOn"), o.OrdinaryGet("onlyAllow")
	if model.Truthy(f) && model.Truthy(a) {
		return s.exit(diagnostic.Event{Kind: diagnostic.PolicyConflict})
	}
	v, flag := a, "onlyAllow"
	if model.Truthy(f) {
		v, flag = f, "failOn"
	}
	if model.Truthy(v) {
		i, err := model.IndexOf(v, model.String(","))
		if err != nil {
			return err
		}
		if i >= 0 {
			return s.diagnostics.Emit(diagnostic.Event{Kind: diagnostic.CommaWarning, Flag: flag})
		}
	}
	return nil
}
func (s *Selector) exit(e diagnostic.Event) error {
	if err := s.diagnostics.Emit(e); err != nil {
		return err
	}
	return &model.PolicyExit{Code: 1, Emitted: true}
}

// Enforce emits only the first violation, returning a terminal, emitted exit.
func (s *Selector) Enforce(records *model.Object, p PreparedPolicies) error {
	for _, k := range records.Keys() {
		v, err := model.Property(records.Get(k), "licenses")
		if err != nil {
			return err
		}
		for _, x := range p.FailOn {
			if model.StrictEqual(v, model.String(x)) {
				return s.exit(diagnostic.Event{Kind: diagnostic.FailOn, Licenses: v})
			}
		}
		if len(p.OnlyAllow) > 0 {
			good := false
			for _, x := range p.OnlyAllow {
				i, err := model.IndexOf(v, model.String(x))
				if err != nil {
					return err
				}
				good = good || i >= 0
			}
			if !good {
				return s.exit(diagnostic.Event{Kind: diagnostic.OnlyAllow, Package: model.String(k), Licenses: v})
			}
		}
	}
	return nil
}
