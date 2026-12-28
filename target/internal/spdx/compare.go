package spdx

import (
	"encoding/json"
	"fmt"
)

// FindRank ports the first-match family lookup of spdx-compare 1.0.0 (MIT).
func FindRank(family RangeFamily, id string) int {
	for i, entry := range family {
		var s string
		if json.Unmarshal(entry, &s) == nil {
			if s == id {
				return i
			}
			continue
		}
		var group []string
		if json.Unmarshal(entry, &group) == nil {
			for _, v := range group {
				if v == id {
					return i
				}
			}
		}
	}
	return -1
}

// Compare implements the indexed comparison operators over the pinned families.
func Compare(op, left, right string) (bool, error) {
	a, e := Parse(left)
	if e != nil {
		return false, e
	}
	if a.Conjunction != "" {
		return false, fmt.Errorf("Error: %q is not a simple license identifier", left)
	}
	b, e := Parse(right)
	if e != nil {
		return false, e
	}
	if b.Conjunction != "" {
		return false, fmt.Errorf("Error: %q is not a simple license identifier", right)
	}
	for _, f := range Ranges() {
		i, j := FindRank(f, a.License), FindRank(f, b.License)
		if i >= 0 && j >= 0 && ((op == "gt" && i > j) || (op == "lt" && i < j) || (op == "eq" && i == j)) {
			return true, nil
		}
	}
	return false, nil
}
