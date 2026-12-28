package spdx

import (
	"encoding/json"
	"hash/fnv"
	"testing"
)

func TestRanges(t *testing.T) {
	r := Ranges()
	b, _ := json.Marshal(r)
	h := fnv.New32a()
	h.Write(b)
	if len(r) != 36 || h.Sum32() != 0xa64106b1 {
		t.Fatalf("%d %x", len(r), h.Sum32())
	}
	groups, count := 0, 0
	seen := map[string]int{}
	for _, f := range r {
		for _, v := range f {
			var s string
			if json.Unmarshal(v, &s) == nil {
				seen[s]++
				count++
			} else {
				var ids []string
				if err := json.Unmarshal(v, &ids); err != nil {
					t.Fatal(err)
				}
				groups++
				for _, id := range ids {
					seen[id]++
					count++
				}
			}
		}
	}
	if groups != 10 || count != 143 || len(seen) != 141 || seen["MPL-1.0"] != 2 || seen["MPL-1.1"] != 2 {
		t.Fatalf("%d %d %d %v", groups, count, len(seen), seen)
	}
}
