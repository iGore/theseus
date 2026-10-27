// Package render implements ordered report formatting without IO or defaults.
package render

import "theseus.local/licensechecker/model"

// RenderOptions is the presence-sensitive CLI view. Files deliberately is not
// part of this view: delivery never suppresses formatting or key mutation.
type RenderOptions struct {
	JSON, CSV, Markdown, Summary, Color, Out model.Value
	CustomFormat, CSVComponentPrefix         model.Value
}
