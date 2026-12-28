package evidence

import "theseus/license-checker/internal/jsvalue"

func typeOrName(v jsvalue.Value) jsvalue.Value {
	a, _ := v.Object.Get("type")
	if jsvalue.Truthy(a) {
		return a
	}
	a, _ = v.Object.Get("name")
	return a
}
func SelectManifestLicense(pkg *jsvalue.Object, current jsvalue.Value) (result jsvalue.Value, err error) {
	defer func() {
		if err == nil && result.Kind == jsvalue.ArrayKind && len(result.Array) == 1 {
			result = result.Array[0]
		}
	}()
	v, _ := pkg.Get("license")
	if !jsvalue.Truthy(v) {
		v, _ = pkg.Get("licenses")
	}
	if !jsvalue.Truthy(v) {
		readme, _ := pkg.Get("readme")
		r, e := Classify(readme)
		if e != nil {
			return current, e
		}
		if jsvalue.Truthy(r) {
			return Classify(readme)
		}
		return current, nil
	}
	if v.Kind == jsvalue.ArrayKind {
		if len(v.Array) == 0 {
			return current, nil
		}
		out := make([]jsvalue.Value, len(v.Array))
		for i, x := range v.Array {
			switch x.Kind {
			case jsvalue.NullKind:
				return current, TypeFailure("Cannot read properties of null (reading 'type')")
			case jsvalue.ObjectKind:
				out[i] = typeOrName(x)
			case jsvalue.StringKind:
				out[i] = x
			default:
				out[i] = jsvalue.Undefined()
			}
		}
		return jsvalue.Array(out), nil
	}
	if v.Kind == jsvalue.ObjectKind {
		v = typeOrName(v)
		if !jsvalue.Truthy(v) {
			return current, nil
		}
		return Classify(v)
	}
	if v.Kind == jsvalue.StringKind {
		return Classify(v)
	}
	return current, nil
}
