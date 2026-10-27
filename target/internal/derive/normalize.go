package derive

import "theseus.local/licensechecker/model"

// NormalizeRecord is deliberately separate from current-node derivation. F-003
// must call it in the sorted loop immediately before F-005 KeepUnknown.
func (d *Deriver) NormalizeRecord(r *model.Object, unknown, color model.Value) error {
	sentinel := func(s string) {
		if model.Truthy(color) {
			s = d.styler.BoldRed(s)
		}
		r.OrdinarySet("licenses", model.String(s))
	}
	if model.Truthy(r.OrdinaryGet("private")) {
		sentinel("UNLICENSED")
	}
	if !model.Truthy(r.OrdinaryGet("licenses")) {
		sentinel("UNKNOWN")
	}
	v := r.OrdinaryGet("licenses")
	if model.Truthy(unknown) && !model.StrictEqual(v, model.String("UNKNOWN")) {
		i, err := model.IndexOf(v, model.String("*"))
		if err != nil {
			return err
		}
		if i >= 0 {
			sentinel("UNKNOWN")
		}
	}
	return nil
}
