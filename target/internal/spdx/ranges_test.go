package spdx

import (
	"encoding/json"
	"testing"
)

func TestRangeTier(t *testing.T) {
	for _, c := range []struct {
		id   string
		tier int
		ok   bool
	}{{"GPL-2.0", 1, true}, {"GPL-2.0-only", 1, true}, {"GPL-3.0", 2, true}, {"MIT", 0, false}, {"Apache-1.0", 0, true}} {
		n, ok := RangeTier(c.id)
		if n != c.tier || ok != c.ok {
			t.Fatalf("%s: %d %v", c.id, n, ok)
		}
	}
}

func TestAllPinnedRanges(t *testing.T) {
	var raw [][]json.RawMessage
	if err := json.Unmarshal(rangeData, &raw); err != nil {
		t.Fatal(err)
	}
	if len(raw) != 36 {
		t.Fatalf("rows %d", len(raw))
	}
	for _, row := range raw {
		for tier, item := range row {
			var ids []string
			var id string
			if json.Unmarshal(item, &id) == nil {
				ids = []string{id}
			} else if err := json.Unmarshal(item, &ids); err != nil {
				t.Fatal(err)
			}
			for _, id := range ids {
				got, ok := RangeTier(id)
				if !ok || got != tier {
					t.Fatalf("%s got %d,%v want %d", id, got, ok, tier)
				}
			}
		}
	}
}
