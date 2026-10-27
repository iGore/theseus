package scan

import "theseus.local/licensechecker/model"

// ResolverOptions forwards values unchanged; it never invokes CLI defaults.
func ResolverOptions(o *model.Object, log func(string, ...model.Value)) model.ResolveOptions {
	return model.ResolveOptions{Start: o.OrdinaryGet("start"), Depth: o.OrdinaryGet("direct"), Dev: !model.Truthy(o.OrdinaryGet("production")) && !model.Truthy(o.OrdinaryGet("development")), Log: log}
}
func DerivationOptions(o *model.Object, root *model.Node) model.DeriveOptions {
	base := model.Null()
	if model.Truthy(o.OrdinaryGet("relativeLicensePath")) && root != nil {
		base = root.Manifest.Get("path")
	}
	return model.DeriveOptions{CustomFormat: o.OrdinaryGet("customFormat"), Unknown: o.OrdinaryGet("unknown"), Color: o.OrdinaryGet("color"), BasePath: base, OriginalArgs: o}
}
