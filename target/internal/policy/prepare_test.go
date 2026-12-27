package policy

import (
	"reflect"
	"testing"
	"theseus/license-checker/internal/jsvalue"
)

func TestPrepare(t *testing.T) {
	for _, c := range []struct {
		a, d        any
		allow, deny []string
	}{{nil, "MIT;ISC", []string{}, []string{"MIT", "ISC"}}, {"MIT; ISC", nil, []string{"MIT", "ISC"}, []string{}}, {"ISC", " ; ", []string{}, []string{}}, {"MIT", "MIT", []string{}, []string{"MIT"}}} {
		p, e := Prepare(jsvalue.NewValue(c.a), jsvalue.NewValue(c.d))
		if e != nil || !reflect.DeepEqual(p.Allow, c.allow) || !reflect.DeepEqual(p.Deny, c.deny) {
			t.Fatalf("%+v %v", p, e)
		}
	}
	_, e := Prepare(jsvalue.Undefined, jsvalue.NewValue(42))
	if e == nil || e.Error() != "checker.split is not a function" {
		t.Fatal(e)
	}
}
