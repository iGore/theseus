package spdx

import (
	_ "embed"
	"encoding/json"
)

//go:embed ranges.json
var rangeData []byte
var ranges = loadRanges()

func loadRanges() [][][]string {
	var raw [][]json.RawMessage
	if err := json.Unmarshal(rangeData, &raw); err != nil {
		panic(err)
	}
	out := make([][][]string, len(raw))
	for i, row := range raw {
		for _, item := range row {
			var s string
			if json.Unmarshal(item, &s) == nil {
				out[i] = append(out[i], []string{s})
			} else {
				var ss []string
				if err := json.Unmarshal(item, &ss); err != nil {
					panic(err)
				}
				out[i] = append(out[i], ss)
			}
		}
	}
	return out
}
func RangeTier(id string) (int, bool) {
	for _, row := range ranges {
		for i, tier := range row {
			for _, s := range tier {
				if id == s {
					return i, true
				}
			}
		}
	}
	return 0, false
}
