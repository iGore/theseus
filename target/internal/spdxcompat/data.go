// Package spdxcompat implements the selected legacy SPDX expression profile.
package spdxcompat

import (
	"embed"
	"encoding/json"
	"sync"
)

//go:embed data/*.json
var assets embed.FS

// Data is constructor input; New takes private copies. BaselineData returns fresh slices.
type Data struct{ Licenses, Deprecated, Exceptions []string }

var baseline = sync.OnceValue(func() Data {
	read := func(name string) []string {
		b, err := assets.ReadFile("data/" + name + ".json")
		if err != nil {
			panic(err)
		}
		var ids []string
		if err = json.Unmarshal(b, &ids); err != nil {
			panic(err)
		}
		return ids
	}
	return Data{read("licenses"), read("deprecated"), read("exceptions")}
})

// BaselineData returns fresh copies of the full embedded pinned lists.
// The private baseline is parsed once; there is never a runtime download.
func BaselineData() Data {
	d := baseline()
	return Data{append([]string(nil), d.Licenses...), append([]string(nil), d.Deprecated...), append([]string(nil), d.Exceptions...)}
}
