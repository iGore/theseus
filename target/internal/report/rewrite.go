package report

import (
	"strings"
	"theseus/license-checker/internal/records"
	"theseus/license-checker/internal/termstyle"
)

type Options struct {
	Color, JSON, CSV, Markdown, Summary bool
	Out, Files, CSVComponentPrefix      string
}
type Renderer struct{ Style termstyle.State }

func (r Renderer) RewriteKeys(rows *records.Set, opts Options) {
	if !opts.Color || opts.Out != "" || opts.JSON || opts.CSV || opts.Markdown {
		return
	}
	for _, key := range rows.Keys() {
		v, ok := rows.Get(key)
		if !ok {
			continue
		}
		parts := strings.Split(key, "@")
		version := "undefined"
		if len(parts) > 1 {
			version = parts[1]
		}
		dest := r.Style.Wrap("blue", parts[0]) + r.Style.Wrap("dim", "@") + r.Style.Wrap("green", version)
		rows.Set(dest, v)
		rows.Delete(key)
	}
}
