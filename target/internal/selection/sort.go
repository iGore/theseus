package selection

import (
	"sort"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

type Options struct {
	Color, Unknown, OnlyUnknown bool
	Styler                      Styler
	Exclude                     jsvalue.Value
	Packages, ExcludePackages   string
	ExcludePrivatePackages      bool
}
type Outcome struct {
	Table       *records.Table
	CallbackErr error
}

func SortAndNormalize(table *records.Table, resolverErr error, opts Options) (Outcome, error) {
	rs := append([]records.Record(nil), table.Records...)
	sort.SliceStable(rs, func(i, j int) bool { return jsvalue.CompareUTF16(rs[i].ID, rs[j].ID) < 0 })
	out := records.NewTable()
	for _, r := range rs {
		n, e := NormalizeLicense(r, opts.Unknown, opts.Color, opts.Styler)
		if e != nil {
			return Outcome{}, e
		}
		if opts.OnlyUnknown {
			var v jsvalue.Value
			for _, f := range n.Fields {
				if f.Key == "licenses" {
					v = jsvalue.NewValue(f.Value)
					break
				}
			}
			yes, e := IsUnknownLicense(v)
			if e != nil {
				return Outcome{}, e
			}
			if !yes {
				continue
			}
		}
		out.Set(n)
	}
	o := jsvalue.NewObject()
	for _, r := range out.Records {
		o.Set(r.ID, jsvalue.NewValue(r))
	}
	ordered := records.NewTable()
	for _, k := range o.OwnKeys() {
		v, _ := o.Get(k)
		ordered.Set(v.Data.(records.Record))
	}
	out = ordered
	if len(out.Records) == 0 {
		resolverErr = EmptyResultError(nil)
	}
	return Outcome{out, resolverErr}, nil
}
