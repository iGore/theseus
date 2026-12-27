package delivery

import (
	"strings"
	"theseus/license-checker/internal/ansi"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func ShouldColorizeOutput(color, out, csv, json, markdown jsvalue.Value) bool {
	return jsvalue.Truthy(color) && !jsvalue.Truthy(out) && !jsvalue.Truthy(csv) && !jsvalue.Truthy(json) && !jsvalue.Truthy(markdown)
}

func RekeyRecords(table *records.Table, styler ansi.Capability) {
	o := jsvalue.NewObject()
	for _, r := range table.Records {
		o.Set(r.ID, jsvalue.NewValue(r))
	}
	keys := o.OwnKeys()
	for _, key := range keys {
		parts := strings.Split(key, "@")
		second := "undefined"
		if len(parts) > 1 {
			second = parts[1]
		}
		dest := styler.Style(parts[0], ansi.Blue) + styler.Style("@", ansi.Dim) + styler.Style(second, ansi.Green)
		value, _ := o.Get(key)
		o.Set(dest, value)
		o.Delete(key)
	}
	table.Records = nil
	for _, key := range o.OwnKeys() {
		v, _ := o.Get(key)
		r, ok := v.Data.(records.Record)
		if !ok {
			continue
		}
		r.ID = key
		table.Records = append(table.Records, r)
	}
}
