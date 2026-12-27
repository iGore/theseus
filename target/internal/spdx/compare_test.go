package spdx

import "testing"

func TestCompareException(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"Classpath-exception-2.0", "Classpath-exception-2.0", true}, {"Classpath-exception-2.0", "", false}, {"", "", true}} {
		if CompareException(c.a, c.b) != c.want {
			t.Fatal(c)
		}
	}
}
func TestCompareLicense(t *testing.T) {
	for _, c := range []struct {
		a, b Expression
		want bool
	}{{Expression{License: "MIT"}, Expression{License: "MIT"}, true}, {Expression{License: "MIT"}, Expression{License: "ISC"}, false}, {Expression{License: "GPL-3.0"}, Expression{License: "GPL-2.0", Plus: true}, true}, {Expression{License: "Apache-1.0"}, Expression{License: "GPL-2.0", Plus: true}, false}, {Expression{License: "GPL-2.0", Plus: true}, Expression{License: "GPL-3.0", Plus: true}, true}} {
		if got := CompareLicense(&c.a, &c.b); got != c.want {
			t.Fatalf("%+v %v", c, got)
		}
	}
}
