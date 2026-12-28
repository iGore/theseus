package report

import (
	"strings"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func schemaKeys(v jsvalue.Value) []string {
	if v.Kind == jsvalue.ObjectKind && v.Object != nil {
		return v.Object.Keys()
	}
	if v.Kind == jsvalue.ArrayKind {
		o := jsvalue.NewObject()
		for i := range v.Array {
			o.Set(jsvalue.ToString(jsvalue.Number(float64(i))), jsvalue.Null())
		}
		return o.Keys()
	}
	return nil
}
func AsCSV(rows *records.Set, schema jsvalue.Value, prefix string) string {
	keys := schemaKeys(schema)
	custom := len(keys) > 0
	head := []string{"module name"}
	if custom {
		head = append(head, keys...)
	} else {
		head = append(head, "license", "repository")
	}
	if prefix != "" {
		head = append([]string{"component"}, head...)
	}
	quote := func(v []string) string { return "\"" + strings.Join(v, "\",\"") + "\"" }
	lines := []string{quote(head)}
	for _, k := range rows.Keys() {
		o, _ := rows.Get(k)
		p := []string{k}
		if prefix != "" {
			p = append([]string{prefix}, p...)
		}
		if custom {
			for _, field := range keys {
				v, _ := o.Get(field)
				p = append(p, jsvalue.ToString(v))
			}
		} else {
			for _, field := range []string{"licenses", "repository"} {
				v, _ := o.Get(field)
				if !jsvalue.Truthy(v) {
					p = append(p, "")
				} else {
					p = append(p, jsvalue.ToString(v))
				}
			}
		}
		lines = append(lines, quote(p))
	}
	return strings.Join(lines, "\n")
}
