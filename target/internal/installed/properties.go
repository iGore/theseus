package installed

import (
	"strconv"
	"theseus.local/licensechecker/model"
)

// Extras are outside read-json final's catch. This marker preserves an uncaught
// property read as a terminal Go return, not a recoverable resolver callback.
type extrasPropertyError struct{ fault *model.Fault }

func (e extrasPropertyError) Error() string  { return e.fault.Error() }
func (e extrasPropertyError) Unwrap() error  { return e.fault }
func (e extrasPropertyError) Terminal() bool { return true }

// These mutation bridges are scoped to the normalizer's boxed-property sites.
// Primitive writes/deletes in the selected non-strict source are no-ops.
func property(v model.Value, k string) model.Value { x, _ := model.Property(v, k); return x }

// arrayIndex accepts only canonical JavaScript array-index property names.
// In particular, leading zeroes and 2^32-1 are ordinary extra properties.
func arrayIndex(k string) (int, bool) {
	n, err := strconv.ParseUint(k, 10, 32)
	if err != nil || n == 4294967295 || strconv.FormatUint(n, 10) != k {
		return 0, false
	}
	return int(n), true
}

func setProperty(v model.Value, k string, x model.Value) error {
	switch v.Kind() {
	case model.ObjectKind:
		v.Object().OrdinarySet(k, x)
	case model.ArrayKind:
		if i, ok := arrayIndex(k); ok {
			return v.Array().SetIndex(i, x)
		} else {
			v.Array().Properties.OrdinarySet(k, x)
		}
	case model.FunctionKind:
		v.Function().Properties.OrdinarySet(k, x)
	case model.ErrorKind:
		v.Error().Properties.OrdinarySet(k, x)
	}
	return nil
}

// fixer.js calls the receiver's method (not Object.prototype.call), so an own
// malformed hasOwnProperty is terminal before the bundle warning/assignment.
func dependencyHasOwn(v model.Value, k string) (bool, error) {
	// Number/Boolean boxes inherit the intrinsic method, but writes to these
	// temporary boxes disappear. Reference receivers may shadow/inherit it.
	if v.Kind() == model.ObjectKind || v.Kind() == model.ArrayKind || v.Kind() == model.FunctionKind || v.Kind() == model.ErrorKind {
		builtin := model.NewObject().OrdinaryGet("hasOwnProperty")
		if !model.StrictEqual(property(v, "hasOwnProperty"), builtin) {
			return false, &model.Fault{Kind: "Type", Stage: "manifest", Operation: "dependencies.hasOwnProperty"}
		}
	}
	keys, err := model.OwnKeys(v)
	if err != nil {
		return false, err
	}
	for _, key := range keys {
		if key == k {
			return true, nil
		}
	}
	return false, nil
}
func deleteProperty(v model.Value, k string) {
	switch v.Kind() {
	case model.ObjectKind:
		v.Object().Delete(k)
	case model.ArrayKind:
		if i, ok := arrayIndex(k); ok {
			v.Array().DeleteIndex(i)
		} else {
			v.Array().Properties.Delete(k)
		}
	}
}
func scriptValue(o model.PropertyView) model.Value {
	v := o.Get("scripts")
	if !model.Truthy(v) {
		v = model.ObjectValue(model.NewObject())
	}
	return v
}
func setScript(o model.PropertyView, k string, x model.Value) error {
	v := scriptValue(o)
	if err := setProperty(v, k, x); err != nil {
		return err
	}
	o.Set("scripts", v)
	return nil
}

// Non-strict primitive receivers are ephemeral boxes: no write survives.
type primitiveManifest struct{ v model.Value }

func (p primitiveManifest) Value() model.Value               { return p.v }
func (p primitiveManifest) Get(k string) model.Value         { return property(p.v, k) }
func (p primitiveManifest) OrdinaryGet(k string) model.Value { return p.Get(k) }
func (p primitiveManifest) Lookup(k string) (model.Value, bool) {
	keys, _ := model.OwnKeys(p.v)
	for _, key := range keys {
		if key == k {
			return p.Get(k), true
		}
	}
	return model.Undefined(), false
}
func (p primitiveManifest) Set(string, model.Value)         {}
func (p primitiveManifest) OrdinarySet(string, model.Value) {}
func (p primitiveManifest) Delete(string)                   {}
func (p primitiveManifest) Keys() []string                  { keys, _ := model.OwnKeys(p.v); return keys }
