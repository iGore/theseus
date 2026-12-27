package report

import (
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

type Renderer struct{}

func NewRenderer() *Renderer { return &Renderer{} }

type RenderOptions struct {
	JSON, CSV, Markdown, Summary     bool
	CSVComponentPrefix, CustomFormat jsvalue.Value
}

func (r *Renderer) Render(table *records.Table, opts RenderOptions) (string, error) {
	if opts.JSON {
		return RenderJSON(table.Records)
	}
	if opts.CSV {
		return AsCSV(table, opts.CustomFormat, opts.CSVComponentPrefix)
	}
	if opts.Markdown {
		s, err := AsMarkDown(table, opts.CustomFormat)
		if err != nil {
			return "", err
		}
		return s + "\n", nil
	}
	if opts.Summary {
		return AsSummary(table)
	}
	return RenderRecords(table.Records)
}
