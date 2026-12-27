package report

import (
	"fmt"
	"strings"

	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func formatKeys(v jsvalue.Value) []string {
	if !jsvalue.Truthy(v) {
		return nil
	}
	switch x := v.Data.(type) {
	case *jsvalue.Object:
		return x.OwnKeys()
	case []jsvalue.Value:
		keys := make([]string, len(x))
		for i := range x {
			keys[i] = fmt.Sprint(i)
		}
		return keys
	case string:
		keys := make([]string, len(x))
		for i := range x {
			keys[i] = fmt.Sprint(i)
		}
		return keys
	}
	return nil
}

func recordValue(r records.Record, key string) jsvalue.Value {
	for _, f := range r.Fields {
		if f.Key == key {
			return jsvalue.NewValue(f.Value)
		}
	}
	return jsvalue.Undefined
}

func concatValue(v jsvalue.Value) (string, error) {
	if _, ok := v.Data.(TreeSymbol); ok {
		return "", fmt.Errorf("TypeError: Cannot convert a Symbol value to a string")
	}
	return jsvalue.ToString(v), nil
}

func CSVRow(record records.Record, format jsvalue.Value, prefix jsvalue.Value) (string, error) {
	values := []jsvalue.Value{}
	if jsvalue.Truthy(prefix) {
		values = append(values, prefix)
	}
	values = append(values, jsvalue.NewValue(record.ID))
	keys := formatKeys(format)
	if record.IsNull {
		key := "licenses"
		if len(keys) > 0 {
			key = keys[0]
		}
		return "", fmt.Errorf("TypeError: Cannot read properties of null (reading '%s')", key)
	}
	if len(keys) == 0 {
		for _, k := range []string{"licenses", "repository"} {
			v := recordValue(record, k)
			if !jsvalue.Truthy(v) {
				v = jsvalue.NewValue("")
			}
			values = append(values, v)
		}
	} else {
		for _, k := range keys {
			values = append(values, recordValue(record, k))
		}
	}
	cols := make([]string, 0, len(values))
	for _, v := range values {
		s, err := concatValue(v)
		if err != nil {
			return "", err
		}
		cols = append(cols, `"`+s+`"`)
	}
	return strings.Join(cols, ","), nil
}

func AsCSV(table *records.Table, format, prefix jsvalue.Value) (string, error) {
	header, err := CSVHeader(format, prefix)
	if err != nil {
		return "", err
	}
	if table == nil {
		return "", fmt.Errorf("TypeError: Cannot convert undefined or null to object")
	}
	lines := []string{header}
	for _, r := range table.Records {
		row, err := CSVRow(r, format, prefix)
		if err != nil {
			return "", err
		}
		lines = append(lines, row)
	}
	return strings.Join(lines, "\n"), nil
}

func CSVHeader(format jsvalue.Value, prefix jsvalue.Value) (string, error) {
	cols := []string{}
	if jsvalue.Truthy(prefix) {
		cols = append(cols, "component")
	}
	cols = append(cols, "module name")
	keys := formatKeys(format)
	if len(keys) == 0 {
		keys = []string{"license", "repository"}
	}
	cols = append(cols, keys...)
	for i := range cols {
		cols[i] = `"` + cols[i] + `"`
	}
	return strings.Join(cols, ","), nil
}
