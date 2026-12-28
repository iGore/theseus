package records

import (
	"strconv"
	"theseus/license-checker/internal/jsvalue"
)

func ProjectCustom(m, out *jsvalue.Object, schema jsvalue.Value, unknown bool) error {
	path, _ := m.Get("path")
	if unknown {
		out.Set("dependencyPath", path)
	}
	keys := []string{}
	values := map[string]jsvalue.Value{}
	switch schema.Kind {
	case jsvalue.ObjectKind, jsvalue.ErrorKind:
		if schema.Object != nil {
			keys = schema.Object.Keys()
			for _, k := range keys {
				values[k], _ = schema.Object.Get(k)
			}
		}
	case jsvalue.ArrayKind:
		for i, v := range schema.Array {
			k := strconv.Itoa(i)
			keys = append(keys, k)
			values[k] = v
		}
	case jsvalue.StringKind:
		for i, r := range schema.Text {
			k := strconv.Itoa(i)
			keys = append(keys, k)
			values[k] = jsvalue.String(string(r))
		}
	}
	for _, k := range keys {
		allowed, e := Include(schema, k)
		if e != nil {
			return e
		}
		if !allowed {
			continue
		}
		v, _ := m.Get(k)
		if jsvalue.Truthy(v) {
			if v.Kind == jsvalue.StringKind {
				out.Set(k, v)
			}
		} else {
			out.Set(k, values[k])
		}
	}
	allowed, e := Include(schema, "path")
	if e != nil {
		return e
	}
	if allowed && path.Kind == jsvalue.StringKind && path.Text != "" {
		out.Set("path", path)
	}
	return nil
}
