package selection

import (
	"reflect"
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func TestRestrictPackages(t *testing.T) {
	s := records.NewSet()
	s.Set("desk@1.0.0", jsvalue.NewObject())
	s.Set("f@1.0.0", jsvalue.NewObject())
	for _, tc := range []struct {
		p, e string
		want []string
	}{{" desk@1.0.0", "", nil}, {"desk@1.0.0", "", []string{"desk@1.0.0"}}, {"desk@1.0.0;f@1.0.0", "desk@1.0.0", []string{"f@1.0.0"}}} {
		got := RestrictPackages(s, tc.p, tc.e).Keys()
		if len(got) != len(tc.want) || (len(got) > 0 && !reflect.DeepEqual(got, tc.want)) {
			t.Fatalf("%+v: %v", tc, got)
		}
	}
}
func TestDeletePrivate(t *testing.T) {
	s := records.NewSet()
	for _, tc := range []struct {
		k string
		p bool
	}{{"a", true}, {"b", false}} {
		o := jsvalue.NewObject()
		o.Set("private", jsvalue.Bool(tc.p))
		s.Set(tc.k, o)
	}
	r := RestrictPackages(s, "", "")
	if got := DeletePrivate(s, r).Keys(); !reflect.DeepEqual(got, []string{"b"}) {
		t.Fatal(got)
	}
	one := records.NewSet()
	o := jsvalue.NewObject()
	o.Set("private", jsvalue.Bool(true))
	one.Set("a", o)
	if len(DeletePrivate(one, one).Keys()) != 0 {
		t.Fatal("private retained")
	}
}
