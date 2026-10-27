package args

import (
	"theseus.local/licensechecker/internal/deliver"
	"theseus.local/licensechecker/internal/render"
	"theseus.local/licensechecker/model"
)

// CLIInputs is the late, presence-sensitive handoff to CLI dispatch. Options and
// Scan share the original bag; consumer views snapshot its values without mode
// selection, policy validation, custom-format decoding or further defaults.
type CLIInputs struct {
	Options       model.ParseOptions
	Help, Version model.Value
	Scan          model.ScanOptions
	Render        render.RenderOptions
	Delivery      deliver.DeliveryOptions
}

// Inputs projects parsed options without changing their values or presence.
// After scanning, the CLI must refresh Render.CustomFormat from the effective
// ScanResult.CustomFormat; this view intentionally retains the pre-scan value.
func Inputs(options model.ParseOptions) CLIInputs {
	o := options.Values
	return CLIInputs{
		Options: options,
		Help:    o.OrdinaryGet("help"), Version: o.OrdinaryGet("version"),
		Scan: model.ScanOptions{Values: o},
		Render: render.RenderOptions{
			JSON: o.OrdinaryGet("json"), CSV: o.OrdinaryGet("csv"),
			Markdown: o.OrdinaryGet("markdown"), Summary: o.OrdinaryGet("summary"),
			Color: o.OrdinaryGet("color"), Out: o.OrdinaryGet("out"),
			CustomFormat: o.OrdinaryGet("customFormat"), CSVComponentPrefix: o.OrdinaryGet("csvComponentPrefix"),
		},
		Delivery: deliver.DeliveryOptions{Files: o.OrdinaryGet("files"), Out: o.OrdinaryGet("out")},
	}
}
