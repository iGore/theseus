package records

import "theseus/license-checker/internal/installed"

func (a *Assembler) Assemble(root *installed.Node, opts Options) (*Set, error) {
	s := NewSet()
	if e := a.Flatten(root, s, opts); e != nil {
		return nil, e
	}
	return s, nil
}
