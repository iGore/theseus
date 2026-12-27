package selection

import (
	"errors"
	"sort"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
	"unicode/utf16"
)

func EmptyResultError(rs []records.Record) error {
	if len(rs) == 0 {
		return errors.New("No packages found in this path..")
	}
	return nil
}

func SelectRecords(rs []records.Record) []records.Record {
	out := make([]records.Record, 0, len(rs))
	out = append(out, rs...)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := utf16.Encode([]rune(out[i].ID)), utf16.Encode([]rune(out[j].ID))
		for k := 0; k < len(a) && k < len(b); k++ {
			if a[k] != b[k] {
				return a[k] < b[k]
			}
		}
		return len(a) < len(b)
	})
	for i := range out {
		out[i] = NormalizeRecord(out[i])
	}

	o := jsvalue.NewObject()
	for _, r := range out {
		o.Set(r.ID, jsvalue.NewValue(r))
	}
	ordered := make([]records.Record, 0, len(out))
	for _, k := range o.OwnKeys() {
		v, _ := o.Get(k)
		ordered = append(ordered, v.Data.(records.Record))
	}
	return ordered
}
