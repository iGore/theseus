package selection

import (
	"strings"
	"theseus/license-checker/internal/ansi"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
	"theseus/license-checker/internal/spdx"
)

func contains(v jsvalue.Value, s string) (bool, error) {
	switch v.Kind {
	case jsvalue.String:
		return strings.Contains(v.Data.(string), s), nil
	case jsvalue.Array:
		for _, x := range v.Data.([]jsvalue.Value) {
			if x.Kind == jsvalue.String && x.Data.(string) == s {
				return true, nil
			}
		}
		return false, nil
	case jsvalue.Null:
		return false, &spdx.TypeError{Message: "Cannot read properties of null (reading 'indexOf')"}
	case jsvalue.UndefinedKind:
		return false, &spdx.TypeError{Message: "Cannot read properties of undefined (reading 'indexOf')"}
	default:
		return false, &spdx.TypeError{Message: "licenses.indexOf is not a function"}
	}
}
func IsUnknownLicense(v jsvalue.Value) (bool, error) {
	b, e := contains(v, "*")
	if e != nil || b {
		return b, e
	}
	return contains(v, "UNKNOWN")
}

type Styler interface {
	Style(string, ...ansi.Style) string
}

func NormalizeLicense(r records.Record, unknown, color bool, styler Styler) (records.Record, error) {
	out := NormalizeRecord(r)
	private := false
	pos := -1
	for i, f := range r.Fields {
		if f.Key == "private" {
			private = jsvalue.Truthy(jsvalue.NewValue(f.Value))
		}
		if f.Key == "licenses" {
			pos = i
		}
	}
	assigned := private || pos < 0 || !jsvalue.Truthy(jsvalue.NewValue(r.Fields[pos].Value))
	i := 0
	for j, f := range out.Fields {
		if f.Key == "licenses" {
			i = j
			break
		}
	}
	if assigned && color && styler != nil {
		out.Fields[i].Value = styler.Style(out.Fields[i].Value.(string), ansi.Bold, ansi.Red)
	}
	v := jsvalue.NewValue(out.Fields[i].Value)
	if unknown && jsvalue.Truthy(v) && !(v.Kind == jsvalue.String && v.Data == "UNKNOWN") {
		b, e := contains(v, "*")
		if e != nil {
			return out, e
		}
		if b {
			x := "UNKNOWN"
			if color && styler != nil {
				x = styler.Style(x, ansi.Bold, ansi.Red)
			}
			out.Fields[i].Value = x
		}
	}
	return out, nil
}
