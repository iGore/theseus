package policy

import (
	"reflect"
	"testing"
)

func TestSplitTokens(t *testing.T) {
	for _, c := range []struct {
		in   string
		want []string
	}{
		{"MIT;ISC", []string{"MIT", "ISC"}}, {" MIT ;; ISC ;MIT ", []string{"MIT", "ISC", "MIT"}}, {" ; ", []string{}}, {"MIT,ISC", []string{"MIT,ISC"}}, {"\uFEFFMIT\uFEFF;\u0085ISC\u0085", []string{"MIT", "\u0085ISC\u0085"}},
	} {
		if got := SplitTokens(c.in); !reflect.DeepEqual(got, c.want) {
			t.Fatalf("%q: %#v", c.in, got)
		}
	}
}
