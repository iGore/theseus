package argv

import (
	"math"
	"theseus/license-checker/internal/jsvalue"
)

func (p *Parser) Clean(args []string) *jsvalue.Object {
	o := p.Raw(args).Data
	o.Delete("argv")
	return o
}

func (p *Parser) Defaults(o *jsvalue.Object) *jsvalue.Object {
	if o == nil {
		o = p.Clean(nil)
	}
	get := func(k string) jsvalue.Value { v, _ := o.Get(k); return v }
	if get("color").Kind == jsvalue.UndefinedKind {
		o.Set("color", p.capability)
	}
	if jsvalue.Truthy(get("json")) || jsvalue.Truthy(get("markdown")) || jsvalue.Truthy(get("csv")) {
		o.Set("color", jsvalue.NewValue(false))
	}
	if !jsvalue.Truthy(get("start")) {
		o.Set("start", jsvalue.NewValue(p.cwd))
	}
	o.Set("relativeLicensePath", jsvalue.NewValue(jsvalue.Truthy(get("relativeLicensePath"))))
	if jsvalue.Truthy(get("direct")) {
		o.Set("direct", jsvalue.NewValue(0))
	} else {
		o.Set("direct", jsvalue.NewValue(math.Inf(1)))
	}
	return o
}
