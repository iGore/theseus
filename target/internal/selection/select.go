package selection

import (
	"errors"
	"sort"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
	"theseus/license-checker/internal/termstyle"
)

func pendingAtBoundary(in *records.Set, prior error) error {
	if len(in.Keys()) == 0 {
		return errors.New("Error: No packages found in this path..")
	}
	return prior
}

type Options struct {
	Unknown, OnlyUnknown, Color, ExcludePrivatePackages bool
	Exclude, Packages, ExcludePackages                  string
}
type Result struct {
	Records *records.Set
	Pending error
}
type Selector struct{ Style termstyle.State }

func (s Selector) Select(in *records.Set, pending error, opts Options) (Result, error) {
	var tokens []string
	var err error
	if opts.Exclude != "" {
		tokens, err = SplitExclusions(opts.Exclude)
		if err != nil {
			return Result{}, err
		}
	}
	keys := in.Keys()
	sort.Slice(keys, func(i, j int) bool { return jsvalue.CompareUTF16(keys[i], keys[j]) < 0 })
	ordered := records.NewSet()
	for _, k := range keys {
		r, _ := in.Get(k)
		if err = NormalizeRecord(r, opts.Unknown, s.Style, opts.Color); err != nil {
			return Result{}, err
		}
		ordered.Set(k, r)
	}
	if opts.OnlyUnknown {
		ordered, err = OnlyUnknown(ordered)
		if err != nil {
			return Result{}, err
		}
	}
	pending = pendingAtBoundary(ordered, pending)
	if opts.Exclude != "" {
		x, e := CompileExclusions(tokens)
		if e != nil {
			return Result{}, e
		}
		ordered, e = FilterLicenses(ordered, x)
		if e != nil {
			return Result{}, e
		}
	}
	out := RestrictPackages(ordered, opts.Packages, opts.ExcludePackages)
	if opts.ExcludePrivatePackages {
		out = DeletePrivate(ordered, out)
	}
	return Result{Records: out, Pending: pending}, nil
}
