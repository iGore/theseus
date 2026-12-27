package report

import (
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func jsonString(s string) string {
	return jsvalue.QuoteJSONString(s)
}

func RenderJSON(rs []records.Record) (string, error) {
	root := jsvalue.NewObject()
	var convert func(any) jsvalue.Value
	convert = func(x any) jsvalue.Value {
		switch v := x.(type) {
		case Undefined:
			return jsvalue.Undefined
		case []any:
			a := make([]jsvalue.Value, len(v))
			for i := range v {
				a[i] = convert(v[i])
			}
			return jsvalue.NewValue(a)
		default:
			return jsvalue.NewValue(v)
		}
	}
	for _, r := range rs {
		fields := jsvalue.NewObject()
		for _, f := range r.Fields {
			fields.DefineOwn(f.Key, convert(f.Value))
		}
		root.DefineOwn(r.ID, jsvalue.NewValue(fields))
	}
	s, err := jsvalue.JSONStringify(jsvalue.NewValue(root))
	if err != nil {
		return "", err
	}
	return s + "\n", nil
}
