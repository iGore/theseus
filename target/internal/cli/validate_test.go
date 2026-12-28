package cli

import (
	"reflect"
	"testing"
	"theseus/license-checker/internal/console"
	j "theseus/license-checker/internal/jsvalue"
)

func TestValidateValue(t *testing.T) {
	c := Context{Cwd: "/audit/desk", Home: "/home/a"}
	for _, tc := range []struct {
		k    Kind
		in   j.Value
		want j.Value
		ok   bool
	}{{Boolean, j.String("false"), j.Bool(false), true}, {Path, j.Bool(false), j.String("/audit/desk/false"), true}, {Path, j.Bool(true), j.Undefined(), false}, {Object, j.String("x"), j.Undefined(), false}} {
		v, ok := ValidateValue("x", tc.in, tc.k, c)
		if ok != tc.ok || ok && (v.Kind != tc.want.Kind || v.Text != tc.want.Text || v.Boolean != tc.want.Boolean) {
			t.Fatalf("%+v %v", v, ok)
		}
	}
}
func TestCleanValues(t *testing.T) {
	o := j.NewObject()
	o.Set("csvComponentPrefix", j.String("  x  "))
	o.Set("out", j.Bool(true))
	o.Set("customFormat", j.String("x"))
	o.Set("mystery", j.Array([]j.Value{j.String(" x "), j.Bool(true)}))
	v := CleanValues(o, Context{Cwd: "/audit/desk"})
	x, _ := v.Get("csvComponentPrefix")
	if x.Text != "x" {
		t.Fatal(x)
	}
	for _, k := range []string{"out", "customFormat"} {
		if _, ok := v.Get(k); ok {
			t.Fatal(k)
		}
	}
	x, _ = v.Get("mystery")
	if x.Kind != j.ArrayKind || x.Array[0].Text != "x" {
		t.Fatal(x)
	}
}
func TestValidateDebugOrder(t *testing.T) {
	var calls []string
	c := Context{Debug: func(v ...j.Value) { calls = append(calls, console.Format(v...)) }}
	v, ok := ValidateValue("help", j.Bool(true), Boolean, c)
	if !ok || !v.Boolean {
		t.Fatal(v, ok)
	}
	want := []string{`test type "help" true "String"`, `test type "help" true "Boolean"`, `OK? true ("help" true "Boolean")`}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("%q", calls)
	}
}
func TestCleanDebugHelp(t *testing.T) {
	var calls []string
	o := j.NewObject()
	o.Set("help", j.Bool(true))
	CleanValues(o, Context{Debug: func(v ...j.Value) { calls = append(calls, console.Format(v...)) }})
	want := []string{"val=[true]", "types= [ [Function: Boolean] ]", "prevalidated val { help: true } true [Function: Boolean]", `test type "help" true "String"`, `test type "help" true "Boolean"`, `OK? true ("help" true "Boolean")`, "validated val { help: true } true [Function: Boolean]", "k=help val=[true] true"}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("%q", calls)
	}
}
