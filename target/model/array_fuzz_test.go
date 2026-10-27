package model

import (
	"reflect"
	"strconv"
	"testing"
)

func FuzzSparseArray(f *testing.F) {
	f.Add([]byte{0, 4, 1, 4, 2, 0, 1, 0})
	f.Add([]byte{0, 0, 1, 0})
	f.Fuzz(func(t *testing.T, ops []byte) {
		a := NewArray()
		present := map[int]bool{}
		length := 0
		for i := 0; i+1 < len(ops) && i < 2048; i += 2 {
			n := int(ops[i+1] % 32)
			if ops[i]%2 == 0 {
				if err := a.SetIndex(n, Undefined()); err != nil {
					t.Fatal(err)
				}
				present[n] = true
				length = max(length, n+1)
			} else {
				a.DeleteIndex(n)
				delete(present, n)
			}
		}
		want := []string{}
		first := -1
		for i := 0; i < length; i++ {
			v, ok := a.LookupIndex(i)
			if ok != present[i] || v.Kind() != UndefinedKind {
				t.Fatal("presence", i)
			}
			if ok {
				want = append(want, strconv.Itoa(i))
				if first < 0 {
					first = i
				}
			}
		}
		keys, err := OwnKeys(ArrayValue(a))
		if err != nil || !reflect.DeepEqual(keys, want) || len(a.Elements) != length {
			t.Fatalf("keys=%v want=%v length=%d", keys, want, length)
		}
		if got, err := IndexOf(ArrayValue(a), Undefined()); err != nil || got != first {
			t.Fatal("indexOf", got, first, err)
		}
	})
}
