package policy

import (
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func LicenseValue(record records.Record) jsvalue.Value {
	for _, f := range record.Fields {
		if f.Key == "licenses" {
			return jsvalue.NewValue(f.Value)
		}
	}
	return jsvalue.Undefined
}
