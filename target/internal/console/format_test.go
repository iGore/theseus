package console

import (
	"strings"
	"testing"
	j "theseus/license-checker/internal/jsvalue"
)

func TestFormat(t *testing.T) {
	for _, tc := range []struct {
		args []j.Value
		want string
	}{{[]j.Value{j.String("arg=%j shRes=%j"), j.String("--help"), j.Null()}, `arg="--help" shRes=null`}, {[]j.Value{j.String("val=%j"), j.Array([]j.Value{j.Bool(true)})}, `val=[true]`}} {
		if got := Format(tc.args...); got != tc.want {
			t.Fatalf("%q != %q", got, tc.want)
		}
	}
}
func TestInspectFunctionAndNestedStrings(t *testing.T) {
	o := j.NewObject()
	o.Set("help", j.Function("Boolean"))
	o.Set("name", j.String("x"))
	got := Format(j.ObjectValue(o), j.Array([]j.Value{j.Function("Boolean")}))
	want := "{ help: [Function: Boolean], name: 'x' } [ [Function: Boolean] ]"
	if got != want {
		t.Fatalf("%q != %q", got, want)
	}
}
func TestMultilinePathObject(t *testing.T) {
	o := j.NewObject()
	o.Set("out", j.PathObject())
	got := Format(j.ObjectValue(o))
	if !strings.HasPrefix(got, "{\n  out: <ref *2> {\n    resolve: [Function: resolve],\n") || !strings.HasSuffix(got, "\n  }\n}") {
		t.Fatal(got)
	}
}
func TestJSONUndefined(t *testing.T) {
	if got := Format(j.String("%j"), j.Undefined()); got != "undefined" {
		t.Fatal(got)
	}
	if got := Format(j.String("%j"), j.Array([]j.Value{j.Undefined()})); got != "[null]" {
		t.Fatal(got)
	}
}
func TestJSONEscaping(t *testing.T) {
	got := Format(j.String("%j"), j.String("<\x00>"))
	if got != `"<\u0000>"` {
		t.Fatal(got)
	}
}
func TestInspectCircularObject(t *testing.T) {
	o := j.NewObject()
	o.Set("self", j.ObjectValue(o))
	if got := Format(j.ObjectValue(o)); got != "{ self: [Circular] }" {
		t.Fatal(got)
	}
}
func TestInspectPropertyKeysAndNestedCycle(t *testing.T) {
	inner := j.NewObject()
	inner.Set("self", j.ObjectValue(inner))
	o := j.NewObject()
	o.Set("@team/a", j.ObjectValue(inner))
	if got := Format(j.ObjectValue(o)); got != "{ '@team/a': { self: [Circular] } }" {
		t.Fatal(got)
	}
	o = j.NewObject()
	o.Set("normal", j.String("x"))
	if got := Format(j.ObjectValue(o)); got != "{ normal: 'x' }" {
		t.Fatal(got)
	}
}
