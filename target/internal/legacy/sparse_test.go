package legacy

import (
	"reflect"
	"testing"

	"theseus.local/licensechecker/model"
)

func TestOutOfOrderOwnSlots(t *testing.T) {
	s := NewStack()
	first := s.Add(func([]model.Value) (model.Value, error) { return model.String("first"), nil })
	second := s.Add(func([]model.Value) (model.Value, error) { return model.Undefined(), nil })
	if err := second(model.String("error")); err != nil {
		t.Fatal(err)
	}
	for _, a := range []*model.Array{s.results, s.errors} {
		keys, err := model.OwnKeys(model.ArrayValue(a))
		if err != nil || !reflect.DeepEqual(keys, []string{"1"}) || len(a.Elements) != 2 {
			t.Fatalf("out-of-order gap: %v %v", keys, err)
		}
		if _, ok := a.LookupIndex(0); ok {
			t.Fatal("gap is present")
		}
	}
	if v, ok := s.results.LookupIndex(1); !ok || v.Kind() != model.UndefinedKind {
		t.Fatal("explicit Undefined result is absent")
	}
	if err := first(); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.errors.LookupIndex(0); ok {
		t.Fatal("successful completion must not fill error hole")
	}
	keys, err := model.OwnKeys(model.ArrayValue(s.results))
	if err != nil || !reflect.DeepEqual(keys, []string{"0", "1"}) {
		t.Fatalf("filled results: %v %v", keys, err)
	}
}
