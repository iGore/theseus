package spdx

import (
	"encoding/json"
	"hash/fnv"
	"reflect"
	"testing"
)

func TestIDs(t *testing.T) {
	for _, x := range []string{"MIT", "LGPL-2.0", "Apache-2.0", "BSD-2-Clause", "bzip2-1.0.5"} {
		if !IsLicenseID(x) {
			t.Fatal(x)
		}
	}
	if IsLicenseID("not-an-ID") {
		t.Fatal("invalid")
	}
	for _, c := range []struct {
		v    []string
		n    int
		hash uint32
	}{{activeIDs, 708, 0xa1012c3c}, {deprecatedIDs, 26, 0x86c8945a}} {
		b, _ := json.Marshal(c.v)
		h := fnv.New32a()
		h.Write(b)
		if len(c.v) != c.n || h.Sum32() != c.hash {
			t.Fatalf("count %d hash %x", len(c.v), h.Sum32())
		}
	}
}

func TestDecodeIDsDirect(t *testing.T) {
	got := decodeIDs([]byte(`["MIT","ISC"]`))
	if !reflect.DeepEqual(got, []string{"MIT", "ISC"}) {
		t.Fatal(got)
	}
	t.Run("malformed panics", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic")
			}
		}()
		decodeIDs([]byte(`[`))
	})
}
