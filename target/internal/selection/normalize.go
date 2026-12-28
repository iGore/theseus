package selection

import (
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
	"theseus/license-checker/internal/termstyle"
)

func NormalizeRecord(record *jsvalue.Object, unknown bool, style termstyle.State, color bool) error {
	set := func(s string) {
		if color {
			s = style.Wrap("bold", style.Wrap("red", s))
		}
		record.Set("licenses", jsvalue.String(s))
	}
	priv, _ := record.Get("private")
	if jsvalue.Truthy(priv) {
		set("UNLICENSED")
	}
	lic, _ := record.Get("licenses")
	if !jsvalue.Truthy(lic) {
		set("UNKNOWN")
		lic, _ = record.Get("licenses")
	}
	if unknown && jsvalue.Truthy(lic) && !(lic.Kind == jsvalue.StringKind && lic.Text == "UNKNOWN") {
		i, err := jsvalue.IndexOf(lic, jsvalue.String("*"))
		if err != nil {
			return err
		}
		if i >= 0 {
			set("UNKNOWN")
		}
	}
	return nil
}
func OnlyUnknown(in *records.Set) (*records.Set, error) {
	out := records.NewSet()
	for _, key := range in.Keys() {
		r, _ := in.Get(key)
		v, _ := r.Get("licenses")
		a, err := jsvalue.IndexOf(v, jsvalue.String("*"))
		if err != nil {
			return nil, err
		}
		if a < 0 {
			a, err = jsvalue.IndexOf(v, jsvalue.String("UNKNOWN"))
			if err != nil {
				return nil, err
			}
		}
		if a >= 0 {
			out.Set(key, r)
		}
	}
	return out, nil
}
