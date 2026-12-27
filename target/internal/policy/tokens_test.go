package policy

import (
	"errors"
	"reflect"
	"testing"
	"theseus/license-checker/internal/jsvalue"
)

func TestSplitPolicyTokens(t *testing.T) {
	for _, c := range []struct {
		in   string
		want []string
	}{{"MIT; ISC", []string{"MIT", "ISC"}}, {" ; MIT ; ; ISC ", []string{"MIT", "ISC"}}, {"MIT,ISC", []string{"MIT,ISC"}}, {" ; ", []string{}}, {"\ufeffMIT\ufeff;\u0085MIT\u0085", []string{"MIT", "\u0085MIT\u0085"}}} {
		got, e := SplitPolicyTokens(jsvalue.NewValue(c.in))
		if e != nil || !reflect.DeepEqual(got, c.want) {
			t.Fatalf("%q: %v %v", c.in, got, e)
		}
	}
	_, e := SplitPolicyTokens(jsvalue.NewValue(42))
	var te *TypeError
	if !errors.As(e, &te) || te.Operation != "checker.split" || te.Message != "checker.split is not a function" {
		t.Fatalf("%v", e)
	}
}
