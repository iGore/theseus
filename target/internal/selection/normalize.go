package selection

import (
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func NormalizeRecord(r records.Record) records.Record {
	out := records.Record{ID: r.ID, Fields: append([]records.Field(nil), r.Fields...)}
	private := false
	pos := -1
	for i, f := range out.Fields {
		if f.Key == "private" {
			private = jsvalue.Truthy(jsvalue.NewValue(f.Value))
		}
		if f.Key == "licenses" {
			pos = i
		}
	}
	if private {
		if pos < 0 {
			out.Fields = append(out.Fields, records.Field{Key: "licenses", Value: "UNLICENSED"})
		} else {
			out.Fields[pos].Value = "UNLICENSED"
		}
	} else if pos < 0 {
		out.Fields = append(out.Fields, records.Field{Key: "licenses", Value: "UNKNOWN"})
	} else if !jsvalue.Truthy(jsvalue.NewValue(out.Fields[pos].Value)) {
		out.Fields[pos].Value = "UNKNOWN"
	}
	return out
}
