package model

import (
	"reflect"
	"testing"
)

func TestSparseArrayPresence(t *testing.T) {
	a := NewArray(Undefined(), String("removed"), Null())
	a.DeleteIndex(1)
	for _, tt := range []struct {
		name    string
		index   int
		present bool
		kind    Kind
	}{
		{"present undefined", 0, true, UndefinedKind},
		{"hole", 1, false, UndefinedKind},
		{"null", 2, true, NullKind},
		{"beyond length", 3, false, UndefinedKind},
		{"negative", -1, false, UndefinedKind},
	} {
		t.Run(tt.name, func(t *testing.T) {
			v, ok := a.LookupIndex(tt.index)
			if ok != tt.present || v.Kind() != tt.kind {
				t.Fatalf("kind=%v present=%v", v.Kind(), ok)
			}
		})
	}
	if _, ok := a.LookupIndex(0); !ok {
		t.Fatal("explicit undefined lost")
	}
	if v, ok := a.LookupIndex(1); ok || v.Kind() != UndefinedKind {
		t.Fatal("delete did not create hole")
	}
	if len(a.Elements) != 3 {
		t.Fatal("delete changed length")
	}
	a.Properties.Set("label", String("extra"))
	a.Properties.Set("length", Number(99))
	keys, err := OwnKeys(ArrayValue(a))
	if err != nil || !reflect.DeepEqual(keys, []string{"0", "2", "label"}) {
		t.Fatalf("keys %v: %v", keys, err)
	}
	if v, _ := Property(ArrayValue(a), "length"); v.Number() != 3 {
		t.Fatal("length enumerable/shadowed")
	}
	if v, _ := Property(ArrayValue(a), "1"); v.Kind() != UndefinedKind {
		t.Fatal("hole value")
	}
	if got, _ := IndexOf(ArrayValue(a), Undefined()); got != 0 {
		t.Fatal(got)
	}
	a.DeleteIndex(0)
	if got, _ := IndexOf(ArrayValue(a), Undefined()); got != -1 {
		t.Fatal("indexOf visits holes", got)
	}
	if got, _ := ToString(ArrayValue(a)); got != ",," {
		t.Fatalf("join %q", got)
	}
	if err := a.SetIndex(4, Undefined()); err != nil {
		t.Fatal(err)
	}
	if _, ok := a.LookupIndex(3); ok {
		t.Fatal("extension gap present")
	}
	if _, ok := a.LookupIndex(4); !ok {
		t.Fatal("assigned undefined absent")
	}
	if err := a.SetIndex(1, String("restored")); err != nil {
		t.Fatal(err)
	}
	keys, _ = OwnKeys(ArrayValue(a))
	if !reflect.DeepEqual(keys, []string{"1", "2", "4", "label"}) {
		t.Fatal(keys)
	}
	if err := a.SetIndex(-1, Null()); err == nil {
		t.Fatal("negative index accepted")
	}
	a.DeleteIndex(-1)
	a.DeleteIndex(99)
}

func TestArrayExtraKeys(t *testing.T) {
	a := NewArray()
	if err := a.SetIndex(2, String("two")); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"01", "-0", "4294967295", "constructor"} {
		a.Properties.Set(key, Undefined())
	}
	keys, err := OwnKeys(ArrayValue(a))
	if err != nil || !reflect.DeepEqual(keys, []string{"2", "01", "-0", "4294967295", "constructor"}) {
		t.Fatal(keys, err)
	}
	if v, err := Property(ArrayValue(a), "constructor"); err != nil || v.Kind() != UndefinedKind {
		t.Fatal("own undefined must shadow inherited", v, err)
	}
	a.Properties.Delete("constructor")
	if v, err := Property(ArrayValue(a), "constructor"); err != nil || v.Kind() != FunctionKind {
		t.Fatal("inherited property", v, err)
	}
	if len(a.Elements) != 3 {
		t.Fatal("extra key changed length")
	}
}

func TestDenseArrayCompatibility(t *testing.T) {
	var a Array
	a.Elements = append(a.Elements, Undefined(), Null())
	for i := range a.Elements {
		if _, ok := a.LookupIndex(i); !ok {
			t.Fatal("dense slot absent", i)
		}
	}
	a.DeleteIndex(0)
	if err := a.SetIndex(0, Undefined()); err != nil {
		t.Fatal(err)
	}
	if _, ok := a.LookupIndex(0); !ok {
		t.Fatal("explicit rewrite absent")
	}
	if !StrictEqual(ArrayValue(&a), ArrayValue(&a)) || StrictEqual(ArrayValue(&a), ArrayValue(NewArray())) {
		t.Fatal("identity")
	}
}
