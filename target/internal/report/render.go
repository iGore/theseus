package report

import (
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func (r Renderer) Render(rows *records.Set, opts Options, schema jsvalue.Value) (string, error) {
	r.RewriteKeys(rows, opts)
	switch {
	case opts.JSON:
		return AsJSON(rows)
	case opts.CSV:
		return AsCSV(rows, schema, opts.CSVComponentPrefix), nil
	case opts.Markdown:
		return AsMarkdown(rows, schema) + "\n", nil
	case opts.Summary:
		return AsSummary(rows)
	default:
		return AsTree(recordsValue(rows))
	}
}
