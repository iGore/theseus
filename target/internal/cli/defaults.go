package cli

import (
	"math"
	j "theseus/license-checker/internal/jsvalue"
)

func Defaults(options Options, cwd string, capability j.Value) Options {
	if options == nil {
		options = j.NewObject()
	}
	get := func(k string) j.Value { v, _ := options.Get(k); return v }
	if get("color").Kind == j.UndefinedKind {
		options.Set("color", capability)
	}
	if j.Truthy(get("json")) || j.Truthy(get("markdown")) || j.Truthy(get("csv")) {
		options.Set("color", j.Bool(false))
	}
	if !j.Truthy(get("start")) {
		options.Set("start", j.String(cwd))
	}
	options.Set("relativeLicensePath", j.Bool(j.Truthy(get("relativeLicensePath"))))
	depth := math.Inf(1)
	if j.Truthy(get("direct")) {
		depth = 0
	}
	options.Set("direct", j.Number(depth))
	return options
}

// Named option accessors preserve the ordered source object for later stages.
func option(o Options, k string) j.Value      { v, _ := o.Get(k); return v }
func optionString(o Options, k string) string { return j.ToString(option(o, k)) }
func Start(o Options) string                  { return optionString(o, "start") }
func JSON(o Options) bool                     { return j.Truthy(option(o, "json")) }
func CSV(o Options) bool                      { return j.Truthy(option(o, "csv")) }
func Markdown(o Options) bool                 { return j.Truthy(option(o, "markdown")) }
func Summary(o Options) bool                  { return j.Truthy(option(o, "summary")) }
func Production(o Options) bool               { return j.Truthy(option(o, "production")) }
func Development(o Options) bool              { return j.Truthy(option(o, "development")) }
func UnknownOption(o Options) bool            { return j.Truthy(option(o, "unknown")) }
func OnlyUnknown(o Options) bool              { return j.Truthy(option(o, "onlyunknown")) }
func RelativeLicensePath(o Options) bool      { return j.Truthy(option(o, "relativeLicensePath")) }
func ExcludePrivatePackages(o Options) bool   { return j.Truthy(option(o, "excludePrivatePackages")) }
func Direct(o Options) float64                { return option(o, "direct").Number }
func Color(o Options) j.Value                 { return option(o, "color") }
func CustomFormat(o Options) j.Value          { return option(o, "customFormat") }
func CustomPath(o Options) j.Value            { return option(o, "customPath") }
func Out(o Options) j.Value                   { return option(o, "out") }
func Files(o Options) j.Value                 { return option(o, "files") }
func Exclude(o Options) j.Value               { return option(o, "exclude") }
func FailOn(o Options) j.Value                { return option(o, "failOn") }
func OnlyAllow(o Options) j.Value             { return option(o, "onlyAllow") }
func Packages(o Options) j.Value              { return option(o, "packages") }
func ExcludePackages(o Options) j.Value       { return option(o, "excludePackages") }
func CSVComponentPrefix(o Options) j.Value    { return option(o, "csvComponentPrefix") }
