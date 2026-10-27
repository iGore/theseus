package args

import (
	"math"
	"theseus.local/licensechecker/model"
)

func (p *Parser) clean(argv []string) (*model.Object, error) {
	r, e := p.Raw(argv)
	if e != nil {
		return nil, e
	}
	r.Values.Delete("argv")
	return r.Values, nil
}

// Defaults mutates the supplied bag. nil alone means omitted input/current argv.
// Deliberately not idempotent: direct true -> 0 -> Infinity on the next call.
func (p *Parser) Defaults(o *model.Object) (model.ParseOptions, error) {
	if o == nil {
		var e error
		o, e = p.clean(nil)
		if e != nil {
			return model.ParseOptions{}, e
		}
	}
	if o.OrdinaryGet("color").Kind() == model.UndefinedKind {
		o.OrdinarySet("color", p.context.ColorSupport)
	}
	if model.Truthy(o.OrdinaryGet("json")) || model.Truthy(o.OrdinaryGet("markdown")) || model.Truthy(o.OrdinaryGet("csv")) {
		o.OrdinarySet("color", model.Bool(false))
	}
	if !model.Truthy(o.OrdinaryGet("start")) {
		o.OrdinarySet("start", model.String(p.context.CWD))
	}
	o.OrdinarySet("relativeLicensePath", model.Bool(model.Truthy(o.OrdinaryGet("relativeLicensePath"))))
	depth := math.Inf(1)
	if model.Truthy(o.OrdinaryGet("direct")) {
		depth = 0
	}
	o.OrdinarySet("direct", model.Number(depth))
	return model.ParseOptions{Values: o}, nil
}

// Parse composes raw/clean followed by defaults exactly once.
func (p *Parser) Parse(argv []string) (model.ParseOptions, error) {
	o, e := p.clean(argv)
	if e != nil {
		return model.ParseOptions{}, e
	}
	return p.Defaults(o)
}
