package selection

import (
	"strings"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func FilterPackages(table *records.Table, packages, excluded string, private bool) *records.Table {
	result := records.NewTable()
	if packages == "" {
		for _, r := range table.Records {
			result.Set(r)
		}
	} else {
		for _, r := range table.Records {
			for _, id := range strings.Split(packages, ";") {
				if r.ID == id {
					result.Set(r)
				}
			}
		}
	}
	if excluded != "" {
		result = records.NewTable()
		ids := strings.Split(excluded, ";")
		for _, r := range table.Records {
			found := false
			for _, id := range ids {
				if r.ID == id {
					found = true
					break
				}
			}
			if !found {
				result.Set(r)
			}
		}
	}
	if private {
		filtered := records.NewTable()
		for _, r := range result.Records {
			p := false
			for _, f := range r.Fields {
				if f.Key == "private" {
					p = jsvalue.Truthy(jsvalue.NewValue(f.Value))
				}
			}
			if !p {
				filtered.Set(r)
			}
		}
		result = filtered
	}
	return result
}
