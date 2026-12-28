package policy

import (
	"errors"
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func TestIndexOfErrorMessage(t *testing.T) {
	if got := (&IndexOfError{}).Error(); got != "TypeError: restricted[item].licenses.indexOf is not a function" {
		t.Fatal(got)
	}
}

func TestFailRecord(t *testing.T) {
	l := Prepare("ISC;UNLICENSED", "")
	for _, c := range []struct {
		v    jsvalue.Value
		want string
	}{
		{jsvalue.String("ISC"), `Found license defined by the --failOn flag: "ISC". Exiting.`},
		{jsvalue.Array([]jsvalue.Value{jsvalue.String("ISC")}), ""},
		{jsvalue.String("isc"), ""},
		{jsvalue.String("\u001b[1m\u001b[31mUNLICENSED\u001b[39m\u001b[22m"), ""},
	} {
		got, err := l.CheckRecord("x@1", c.v)
		if got != c.want || err != nil {
			t.Fatal(got, err)
		}
	}
}
func TestInvalidReceiver(t *testing.T) {
	got, err := Prepare("", "MIT").CheckRecord("x", jsvalue.Number(7))
	var typed *IndexOfError
	if got != "" || !errors.As(err, &typed) || err.Error() != "TypeError: restricted[item].licenses.indexOf is not a function" {
		t.Fatal(got, err)
	}
	got, err = Prepare("", "").CheckRecord("x", jsvalue.Number(7))
	if got != "" || err != nil {
		t.Fatal(got, err)
	}
	got, err = Prepare("", "UNLICENSED").CheckRecord("x", jsvalue.String("\u001b[1m\u001b[31mUNLICENSED\u001b[39m\u001b[22m"))
	if got != "" || err != nil {
		t.Fatal(got, err)
	}
}
func TestCheck(t *testing.T) {
	set := records.NewSet()
	a := jsvalue.NewObject()
	b := jsvalue.NewObject()
	a.Set("licenses", jsvalue.String("ISC"))
	b.Set("licenses", jsvalue.String("MIT"))
	set.Set("a", a)
	set.Set("b", b)
	got, err := Prepare("", "ISC").Check(set)
	if err != nil || got != `Package "b" is licensed under "MIT" which is not permitted by the --onlyAllow flag. Exiting.` {
		t.Fatal(got, err)
	}
	if x, _ := set.Get("a"); x != a {
		t.Fatal("mutated")
	}
	if x, _ := set.Get("b"); x != b {
		t.Fatal("mutated")
	}
	got, err = Prepare("MIT; ISC", "").Check(set)
	if err != nil || got != `Found license defined by the --failOn flag: "ISC". Exiting.` {
		t.Fatal(got, err)
	}
	a.Set("licenses", jsvalue.String("Apache License, Version 2.0"))
	got, err = Prepare("Apache License, Version 2.0", "").Check(set)
	if err != nil || got != `Found license defined by the --failOn flag: "Apache License, Version 2.0". Exiting.` {
		t.Fatal(got, err)
	}
	got, err = Prepare("", "ISC").Check(records.NewSet())
	if err != nil || got != "" {
		t.Fatal(got, err)
	}
}
func TestAllowRecord(t *testing.T) {
	arr := jsvalue.Array([]jsvalue.Value{jsvalue.String("BSD-3-Clause"), jsvalue.String("MIT")})
	for _, c := range []struct {
		allow, key string
		v          jsvalue.Value
		want       string
	}{
		{"MIT;ISC", "x@1", jsvalue.String("BSD"), `Package "x@1" is licensed under "BSD" which is not permitted by the --onlyAllow flag. Exiting.`},
		{"MIT", "x@1", jsvalue.String("MIT OR ISC"), ""},
		{"MIT", "x@1", jsvalue.Array([]jsvalue.Value{jsvalue.String("MIT OR ISC"), jsvalue.String("BSD")}), `Package "x@1" is licensed under "MIT OR ISC,BSD" which is not permitted by the --onlyAllow flag. Exiting.`},
		{"ISC;MIT", "x@1", arr, ""},
		{"ISC", "b@1.0.0", arr, `Package "b@1.0.0" is licensed under "BSD-3-Clause,MIT" which is not permitted by the --onlyAllow flag. Exiting.`},
	} {
		got, err := Prepare("", c.allow).CheckRecord(c.key, c.v)
		if got != c.want || err != nil {
			t.Fatalf("%q %v", got, err)
		}
	}
}
