package argv

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"theseus/license-checker/internal/diag"
	"theseus/license-checker/internal/jsvalue"
)

func TestCleanupExactArguments(t *testing.T) {
	tests := []struct {
		key      string
		value    jsvalue.Value
		expected [][]any
	}{
		{"start", jsvalue.NewValue(" hi "), [][]any{
			{"val=%j", []jsvalue.Value{jsvalue.NewValue(" hi ")}},
			{"types=", []any{jsvalue.Function{Name: "String"}}},
			{"string %j", jsvalue.NewValue(" hi ")},
			{"prevalidated val", "OBJECT:hi", jsvalue.NewValue("hi"), jsvalue.Function{Name: "String"}},
			{"test type %j %j %j", "start", jsvalue.NewValue("hi"), "String"},
			{"OK? %j (%j %j %j)", true, "start", jsvalue.NewValue("hi"), "String"},
			{"validated val", "OBJECT:hi", jsvalue.NewValue("hi"), jsvalue.Function{Name: "String"}},
			{"k=%s val=%j", "start", []jsvalue.Value{jsvalue.NewValue("hi")}, jsvalue.NewValue("hi")},
		}},
		{"x", jsvalue.NewValue(" null "), [][]any{
			{"val=%j", []jsvalue.Value{jsvalue.NewValue(" null ")}},
			{"types=", []any{false, true, nil, jsvalue.Function{Name: "String"}, jsvalue.Function{Name: "Array"}}},
			{"string %j", jsvalue.NewValue(" null ")},
			{"jsonable %j", jsvalue.NewValue(nil)},
			{"k=%s val=%j", "x", []jsvalue.Value{jsvalue.NewValue(nil)}, jsvalue.NewValue(nil)},
		}},
	}
	for _, tt := range tests {
		o := jsvalue.NewObject()
		o.Set(tt.key, tt.value)
		var calls [][]any
		CleanValues(o, Context{Debug: func(args ...any) {
			a := append([]any(nil), args...)
			for i, v := range a {
				if obj, ok := v.(*jsvalue.Object); ok {
					x, _ := obj.Get(tt.key)
					a[i] = "OBJECT:" + jsvalue.ToString(x)
				}
			}
			calls = append(calls, a)
		}})
		if !reflect.DeepEqual(calls, tt.expected) {
			t.Fatalf("%s:\n%#v\n%#v", tt.key, calls, tt.expected)
		}
	}
	o := jsvalue.NewObject()
	o.Set("customFormat", jsvalue.NewValue("bad"))
	var out, errout bytes.Buffer
	con := diag.NewConsole(&out, &errout, diag.Profile{Depth: -1})
	CleanValues(o, Context{Debug: con.Error})
	if !strings.HasSuffix(errout.String(), "k=customFormat val=[] undefined\n") {
		t.Fatal(errout.String())
	}
	out.Reset()
	errout.Reset()
	o.Set("customFormat", jsvalue.NewValue("bad"))
	CleanValues(o, Context{})
	if out.Len() != 0 || errout.Len() != 0 {
		t.Fatal("debug off emitted output")
	}
}

func TestCleanupDebugSequence(t *testing.T) {
	o := jsvalue.NewObject()
	o.Set("customFormat", jsvalue.NewValue("bad"))
	var calls [][]any
	CleanValues(o, Context{Debug: func(args ...any) { calls = append(calls, append([]any(nil), args...)) }})
	names := []string{"val=%j", "types=", "string %j", "prevalidated val"}
	for range 7 {
		names = append(names, "test type %j %j %j")
	}
	names = append(names, "OK? %j (%j %j %j)", "invalid: customFormat=bad", "VAL HAS NO LENGTH, DELETE IT", "k=%s val=%j")
	got := make([]string, len(calls))
	for i, c := range calls {
		got[i], _ = c[0].(string)
	}
	if !reflect.DeepEqual(got, names) {
		t.Fatalf("%v", got)
	}
	for i, n := range []string{"String", "Boolean", "url", "Number", "path", "Stream", "Date"} {
		if !reflect.DeepEqual(calls[4+i], []any{"test type %j %j %j", "customFormat", jsvalue.NewValue("bad"), n}) {
			t.Fatal(calls[4+i])
		}
	}
	if !reflect.DeepEqual(calls[11], []any{"OK? %j (%j %j %j)", false, "customFormat", jsvalue.NewValue("bad"), jsvalue.Undefined}) {
		t.Fatal(calls[11])
	}
	if !reflect.DeepEqual(calls[12], []any{"invalid: customFormat=bad", CustomFormatDescriptor}) {
		t.Fatal(calls[12])
	}
	if !reflect.DeepEqual(calls[13], []any{"VAL HAS NO LENGTH, DELETE IT", []jsvalue.Value{}, "customFormat", -1}) {
		t.Fatal(calls[13])
	}
	last := calls[len(calls)-1]
	if len(last) != 4 || last[1] != "customFormat" || !reflect.DeepEqual(last[2], []jsvalue.Value{}) || last[3] != jsvalue.Undefined {
		t.Fatal(last)
	}
	o = jsvalue.NewObject()
	o.Set("start", jsvalue.NewValue(" hi "))
	calls = nil
	CleanValues(o, Context{Debug: func(a ...any) { calls = append(calls, append([]any(nil), a...)) }})
	if !reflect.DeepEqual(calls[1][1], []any{jsvalue.Function{Name: "String"}}) {
		t.Fatal(calls[1])
	}
}

func TestCleanupDebugPathRejectedAndUnknown(t *testing.T) {
	o := jsvalue.NewObject()
	o.Set("out", jsvalue.NewValue(true))
	var calls [][]any
	CleanValues(o, Context{Debug: func(args ...any) { calls = append(calls, append([]any(nil), args...)) }})
	var attempts []any
	for _, c := range calls {
		if c[0] == "test type %j %j %j" {
			attempts = append(attempts, c[3])
			if c[3] == "Stream" && c[2] != jsvalue.Undefined {
				t.Fatal(c)
			}
		}
	}
	if !reflect.DeepEqual(attempts, []any{"String", "Boolean", "url", "Number", "path", "Stream", "Date"}) {
		t.Fatal(attempts)
	}
	o = jsvalue.NewObject()
	o.Set("x", jsvalue.NewValue(" null "))
	calls = nil
	CleanValues(o, Context{Debug: func(args ...any) { calls = append(calls, append([]any(nil), args...)) }})
	found := false
	for _, c := range calls {
		if c[0] == "jsonable %j" && c[1] == jsvalue.NewValue(nil) {
			found = true
		}
	}
	if !found {
		t.Fatal(calls)
	}
}

func TestCleanValues(t *testing.T) {
	o := jsvalue.NewObject()
	o.Set("x", jsvalue.NewValue([]jsvalue.Value{jsvalue.NewValue(" false "), jsvalue.NewValue("null"), jsvalue.NewValue("007")}))
	o.Set("customFormat", jsvalue.NewValue("bad"))
	o.Set("out", jsvalue.NewValue(true))
	var calls []string
	CleanValues(o, Context{CWD: "/scan", Debug: func(args ...any) {
		if s, ok := args[0].(string); ok {
			calls = append(calls, s)
		}
	}})
	v, _ := o.Get("x")
	want := []jsvalue.Value{jsvalue.NewValue(false), jsvalue.NewValue(nil), jsvalue.NewValue("007")}
	if v.Kind != jsvalue.Array || !reflect.DeepEqual(v.Data, want) {
		t.Fatalf("%v", v)
	}
	if _, ok := o.Get("customFormat"); ok {
		t.Fatal("customFormat retained")
	}
	if _, ok := o.Get("out"); ok {
		t.Fatal("invalid out retained")
	}
	for _, s := range []string{"val=%j", "types=", "string %j", "jsonable %j", "prevalidated val", "test type %j %j %j", "OK? %j (%j %j %j)", "invalid: customFormat=bad", "VAL HAS NO LENGTH, DELETE IT", "k=%s val=%j"} {
		found := false
		for _, c := range calls {
			if c == s {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing debug %q: %v", s, calls)
		}
	}
}

func TestValidateCustomFormat(t *testing.T) {
	for _, v := range []any{"{}", "bad", true, jsvalue.NewObject()} {
		if ValidateCustomFormat(jsvalue.NewValue(v)) {
			t.Fatalf("unexpected match %v", v)
		}
	}
	if !ValidateCustomFormat(jsvalue.NewValue(CustomFormatDescriptor)) {
		t.Fatal("identity not accepted")
	}
}

func TestValidatePath(t *testing.T) {
	for _, tt := range []struct {
		v    any
		want any
		ok   bool
	}{
		{true, nil, false}, {false, "/scan/false", true}, {nil, nil, true}, {"~/licenses", "/home/analyst/licenses", true},
	} {
		got, ok := ValidatePath(jsvalue.NewValue(tt.v), "/scan", "/home/analyst")
		if ok != tt.ok || (ok && got != jsvalue.NewValue(tt.want)) {
			t.Fatalf("%v: %v %v", tt.v, got, ok)
		}
	}
}

func TestValidateBoolean(t *testing.T) {
	for _, tt := range []struct {
		v    any
		want bool
	}{
		{"0", false}, {"false", false}, {"null", false}, {"2", true}, {"hello", true}, {false, false}, {"", false}, {"0x10", true}, {"0x0", false}, {" false ", true},
	} {
		if got := ValidateBoolean(jsvalue.NewValue(tt.v)); got != jsvalue.NewValue(tt.want) {
			t.Fatalf("%v: %v", tt.v, got)
		}
	}
}

func TestValidateString(t *testing.T) {
	for _, tt := range []struct {
		v    jsvalue.Value
		want string
	}{
		{jsvalue.NewValue(true), "true"}, {jsvalue.NewValue("null"), "null"}, {jsvalue.NewValue(""), ""},
	} {
		if got := ValidateString(tt.v); got != jsvalue.NewValue(tt.want) {
			t.Fatal(got)
		}
	}
}
