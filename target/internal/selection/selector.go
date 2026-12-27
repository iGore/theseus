package selection

import (
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
	"theseus/license-checker/internal/spdx"
)

type Selector struct {
	engine *spdx.Engine
	styler Styler
}

func NewSelector(engine *spdx.Engine, styler Styler) *Selector { return &Selector{engine, styler} }
func (s *Selector) Select(table *records.Table, resolverErr error, opts Options) (Outcome, error) {
	tokens, err := TokenizeExclude(opts.Exclude)
	if err != nil {
		return Outcome{}, err
	}
	opts.Styler = s.styler
	out, err := SortAndNormalize(table, resolverErr, opts)
	if err != nil {
		return Outcome{}, err
	}
	if jsvalue.Truthy(opts.Exclude) {
		ex, e := ClassifyExclusions(tokens, s.engine)
		if e != nil {
			return Outcome{}, e
		}
		out.Table, e = FilterLicenses(out.Table, ex, s.engine)
		if e != nil {
			return Outcome{}, e
		}
	}
	out.Table = FilterPackages(out.Table, opts.Packages, opts.ExcludePackages, opts.ExcludePrivatePackages)
	return out, nil
}
