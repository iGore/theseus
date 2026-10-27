package model

import (
	"reflect"
	"testing"
)

func FuzzObjectMutation(f *testing.F) {
	for _, s := range []string{"2,01,a,2", "__proto__,constructor", "4294967294,4294967295"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		o := NewObject()
		for i, k := range []rune(s) {
			key := string(k)
			o.Set(key, Number(float64(i)))
			if i%3 == 0 {
				o.Delete(key)
				o.Set(key, Undefined())
			}
		}
		seen := map[string]bool{}
		for _, k := range o.Keys() {
			if seen[k] {
				t.Fatal("duplicate")
			}
			seen[k] = true
			if _, ok := o.Lookup(k); !ok {
				t.Fatal("enumerated missing")
			}
		}
		if !reflect.DeepEqual(o.Keys(), o.Keys()) {
			t.Fatal("unstable")
		}
	})
}
