package derive

import (
	"context"
	"strings"
	"theseus.local/licensechecker/model"
)

func (d *Deriver) refreshReadme(ctx context.Context, n model.PropertyView) error {
	v := n.OrdinaryGet("readme")
	refresh := !model.Truthy(v)
	if !refresh {
		if v.Kind() != model.StringKind {
			return &model.Fault{Kind: "Type", Stage: "derive", Operation: "match", Message: "readme.match is not a function"}
		}
		refresh = strings.Contains(strings.ToLower(regexString(v.JSString())), "no readme data found")
	}
	if !refresh {
		return nil
	}
	p, err := nodePath(n)
	if err != nil {
		return err
	}
	p = join(p, "README.md")
	exists, err := d.exists(ctx, p)
	if err != nil || !exists {
		return err
	}
	s, err := d.read(ctx, p)
	if err != nil {
		return err
	}
	n.OrdinarySet("readme", model.String(s))
	return nil
}

func (d *Deriver) licenses(n model.PropertyView, r *model.Object) error {
	v := n.OrdinaryGet("license")
	if !model.Truthy(v) {
		v = n.OrdinaryGet("licenses")
	}
	set := func(v model.Value) error {
		x, e := d.classifier.Classify(v)
		if e == nil {
			r.OrdinarySet("licenses", x)
		}
		return e
	}
	switch {
	case v.Kind() == model.ArrayKind && v.Array() != nil && len(v.Array().Elements) > 0:
		a := model.NewArray(make([]model.Value, len(v.Array().Elements))...)
		for i := range v.Array().Elements {
			entry, present := v.Array().LookupIndex(i)
			if !present {
				a.DeleteIndex(i)
				continue
			}
			val := model.Undefined()
			switch {
			case isObject(entry):
				var err error
				val, err = model.Property(entry, "type")
				if err != nil {
					return err
				}
				if !model.Truthy(val) {
					val, err = model.Property(entry, "name")
					if err != nil {
						return err
					}
				}
			case entry.Kind() == model.StringKind:
				val = entry
			}
			if err := a.SetIndex(i, val); err != nil {
				return err
			}
		}
		r.OrdinarySet("licenses", model.ArrayValue(a))
	case model.Truthy(v) && isObject(v):
		typ, err := model.Property(v, "type")
		if err != nil {
			return err
		}
		if !model.Truthy(typ) {
			typ, err = model.Property(v, "name")
			if err != nil {
				return err
			}
		}
		if model.Truthy(typ) {
			if err = set(typ); err != nil {
				return err
			}
		}
	case v.Kind() == model.StringKind && model.Truthy(v):
		if err := set(v); err != nil {
			return err
		}
	case !model.Truthy(v):
		readme := n.OrdinaryGet("readme")
		x, err := d.classifier.Classify(readme)
		if err != nil {
			return err
		}
		if model.Truthy(x) {
			if err = set(readme); err != nil {
				return err
			}
		}
	}
	x := r.OrdinaryGet("licenses")
	if x.Kind() == model.ArrayKind && x.Array() != nil && len(x.Array().Elements) == 1 {
		r.OrdinarySet("licenses", x.Array().Elements[0])
	}
	return nil
}
