package render

import (
	"strings"
	"theseus.local/licensechecker/model"
)

func customKeys(format model.Value) ([]string, error) {
	if !model.Truthy(format) {
		return nil, nil
	}
	return model.OwnKeys(format)
}
func text(v model.Value) (string, error) { return model.ToString(v) }
func keyText(k string) string            { return model.KeyJSString(k).String() }

// AsCSV returns literal, deliberately unescaped source-compatible CSV.
func AsCSV(records *model.Object, format, prefix model.Value) (string, error) {
	keys, e := customKeys(format)
	if e != nil {
		return "", e
	}
	head := []string{}
	pre := ""
	if model.Truthy(prefix) {
		pre, e = text(prefix)
		if e != nil {
			return "", e
		}
		head = append(head, "component")
	}
	head = append(head, "module name")
	if len(keys) > 0 {
		for _, k := range keys {
			head = append(head, keyText(k))
		}
	} else {
		head = append(head, "license", "repository")
	}
	wrap := func(a []string) string { return `"` + strings.Join(a, `","`) + `"` }
	lines := []string{wrap(head)}
	for _, k := range records.Keys() {
		row := []string{}
		if model.Truthy(prefix) {
			row = append(row, pre)
		}
		row = append(row, keyText(k))
		fields := keys
		if len(keys) == 0 {
			fields = []string{"licenses", "repository"}
		}
		for _, f := range fields {
			v, e := model.Property(records.Get(k), f)
			if e != nil {
				return "", e
			}
			if len(keys) == 0 && !model.Truthy(v) {
				v = model.String("")
			}
			s, e := text(v)
			if e != nil {
				return "", e
			}
			row = append(row, s)
		}
		lines = append(lines, wrap(row))
	}
	return strings.Join(lines, "\n"), nil
}
