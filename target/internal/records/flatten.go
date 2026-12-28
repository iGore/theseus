package records

import (
	"fmt"
	"theseus/license-checker/internal/installed"
	"theseus/license-checker/internal/jsvalue"
)

type Assembler struct{ Collector Collector }

func (a *Assembler) Flatten(n *installed.Node, s *Set, opts Options) error {
	if n == nil {
		field := "name"
		if opts.Relative {
			field = "path"
		}
		return fmt.Errorf("TypeError: Cannot read properties of undefined (reading '%s')", field)
	}
	m := n.Manifest
	if m == nil {
		m = jsvalue.NewObject()
	}
	name, _ := m.Get("name")
	version, _ := m.Get("version")
	key := jsvalue.ToString(name) + "@" + jsvalue.ToString(version)
	if _, exists := s.Get(key); exists {
		return nil
	}
	if opts.Production && n.Extraneous || opts.Development && !n.Extraneous && !n.Root {
		return nil
	}
	out := jsvalue.NewObject()
	out.Set("licenses", jsvalue.String("UNKNOWN"))
	s.Set(key, out)
	if n.Path != "" {
		m.Set("path", jsvalue.String(n.Path))
	}
	if e := ProjectMetadata(m, out, opts.Schema); e != nil {
		return e
	}
	if e := ProjectCustom(m, out, opts.Schema, opts.Unknown); e != nil {
		return e
	}
	if e := ProjectEvidence(a.Collector, m, out, opts); e != nil {
		return e
	}
	for _, edge := range n.Dependencies {
		if edge.Node != nil {
			if e := a.Flatten(edge.Node, s, opts); e != nil {
				return e
			}
		}
	}
	if !jsvalue.Truthy(name) || !jsvalue.Truthy(version) {
		s.Delete(key)
	}
	return nil
}
