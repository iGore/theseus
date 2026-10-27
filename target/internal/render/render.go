package render

import (
	"strings"
	"theseus.local/licensechecker/model"
)

// Styler is the renderer-owned application color contract.
type Styler interface {
	Blue(string) string
	Dim(string) string
	Green(string) string
}

// Renderer performs CLI mutation then dispatch, never writes output.
type Renderer struct{ s Styler }

// New binds an invocation-local styler; nil means globally disabled styling.
func New(s Styler) *Renderer { return &Renderer{s} }

// Format mutates the same records object before selecting the first truthy mode.
func (r *Renderer) Format(records *model.Object, o RenderOptions) (string, error) {
	if records == nil {
		return "", &model.Fault{Kind: "Type", Stage: "render", Operation: "Format", Message: "missing records"}
	}
	if model.Truthy(o.Color) && !model.Truthy(o.Out) && !model.Truthy(o.JSON) && !model.Truthy(o.CSV) && !model.Truthy(o.Markdown) {
		for _, k := range records.Keys() {
			parts := strings.Split(k, "@")
			name := parts[0]
			version := "undefined"
			if len(parts) > 1 {
				version = parts[1]
			}
			at := "@"
			if r.s != nil {
				name = r.s.Blue(name)
				at = r.s.Dim(at)
				version = r.s.Green(version)
			}
			records.OrdinarySet(name+at+version, records.OrdinaryGet(k))
			records.Delete(k)
		}
	}
	switch {
	case model.Truthy(o.JSON):
		s, e := EncodeJSON(model.ObjectValue(records), "  ")
		return s + "\n", e
	case model.Truthy(o.CSV):
		return AsCSV(records, o.CustomFormat, o.CSVComponentPrefix)
	case model.Truthy(o.Markdown):
		s, e := AsMarkdown(records, o.CustomFormat)
		return s + "\n", e
	case model.Truthy(o.Summary):
		return AsSummary(records)
	default:
		return AsTree(records)
	}
}
