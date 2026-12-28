package report

import (
	"strings"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func AsMarkdown(rows *records.Set, schema jsvalue.Value) string {
	keys := schemaKeys(schema)
	var lines []string
	for _, k := range rows.Keys() {
		o, _ := rows.Get(k)
		repo, _ := o.Get("repository")
		lic, _ := o.Get("licenses")
		if len(keys) == 0 {
			lines = append(lines, "["+k+"]("+jsvalue.ToString(repo)+") - "+jsvalue.ToString(lic))
			continue
		}
		lines = append(lines, " - **["+k+"]("+jsvalue.ToString(repo)+")**")
		for _, field := range keys {
			v, _ := o.Get(field)
			lines = append(lines, "    - "+field+": "+jsvalue.ToString(v))
		}
	}
	return strings.Join(lines, "\n")
}
