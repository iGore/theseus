package spdx

import (
	_ "embed"
	"encoding/json"
)

// spdx-ranges 2.1.1, CC0-1.0: ordered rank families.
//
//go:embed ranges.json
var rangeData []byte

// RangeFamily holds JSON string or array entries for each rank.
type RangeFamily []json.RawMessage

func Ranges() []RangeFamily {
	var r []RangeFamily
	if err := json.Unmarshal(rangeData, &r); err != nil {
		panic(err)
	}
	return r
}
