package records

import (
	"errors"
	"theseus/license-checker/internal/evidence"
	"theseus/license-checker/internal/jsvalue"
)

type Collector interface {
	Collect(evidence.Input, *jsvalue.Object) error
}
type Options struct {
	Schema                                          jsvalue.Value
	Unknown, Production, Development, Relative, CSV bool
	Root                                            string
}

func ProjectEvidence(c Collector, m, out *jsvalue.Object, opts Options) error {
	p, _ := m.Get("private")
	if jsvalue.Truthy(p) {
		out.Set("private", jsvalue.Bool(true))
	}
	if c == nil {
		return errors.New("missing evidence collector")
	}
	return c.Collect(evidence.Input{Package: m, Root: opts.Root, Relative: opts.Relative, CSV: opts.CSV, Custom: jsvalue.Truthy(opts.Schema), Include: func(k string) bool { v, e := Include(opts.Schema, k); return e == nil && v }}, out)
}
