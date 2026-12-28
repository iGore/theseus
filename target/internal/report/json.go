package report

import (
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func recordsValue(rows *records.Set) jsvalue.Value {
	o := jsvalue.NewObject()
	for _, key := range rows.Keys() {
		v, _ := rows.Get(key)
		o.Set(key, jsvalue.ObjectValue(v))
	}
	return jsvalue.ObjectValue(o)
}
func AsJSON(rows *records.Set) (string, error) {
	s, e := jsvalue.Stringify(recordsValue(rows))
	if e != nil {
		return "", e
	}
	return s + "\n", nil
}
