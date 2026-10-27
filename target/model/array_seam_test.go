package model_test

import (
	"reflect"
	"testing"

	"theseus.local/licensechecker/internal/orderedjson"
	"theseus.local/licensechecker/model"
)

func TestDecodedArrayIsDense(t *testing.T) {
	v, err := orderedjson.DecodeJSON([]byte(`[null,0,"",false]`))
	if err != nil {
		t.Fatal(err)
	}
	keys, err := model.OwnKeys(v)
	if err != nil || !reflect.DeepEqual(keys, []string{"0", "1", "2", "3"}) {
		t.Fatal(keys, err)
	}
	for i := range v.Array().Elements {
		if _, ok := v.Array().LookupIndex(i); !ok {
			t.Fatal("JSON created hole", i)
		}
	}
	v.Array().DeleteIndex(1)
	if err := v.Array().SetIndex(2, model.Undefined()); err != nil {
		t.Fatal(err)
	}
	if s, err := model.ToString(v); err != nil || s != ",,,false" {
		t.Fatal(s, err)
	}
	if i, err := model.IndexOf(v, model.Undefined()); err != nil || i != 2 {
		t.Fatal(i, err)
	}
}
