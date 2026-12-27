package jsvalue

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestJSONStringEscapedSeparators(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{`\u2028`, `"\\u2028"`},
		{`\u2029`, `"\\u2029"`},
		{"\u2028", "\"\u2028\""},
		{"\u2029", "\"\u2029\""},
	} {
		got, err := JSONStringify(NewValue(tc.input))
		if err != nil || got != tc.want {
			t.Fatalf("%q -> %q want %q (%v)", tc.input, got, tc.want, err)
		}
	}
	for _, s := range []string{`\u2028`, `\u2029`, "\u2028", "\u2029", `\\u2028`, "x\\\u2028"} {
		got, err := JSONStringify(NewValue(s))
		if err != nil {
			t.Fatal(err)
		}
		var decoded string
		if err := json.Unmarshal([]byte(got), &decoded); err != nil || decoded != s {
			t.Fatalf("%q -> %q -> %q: %v", s, got, decoded, err)
		}
		if s == "\u2028" || s == "\u2029" {
			if got != "\""+s+"\"" {
				t.Fatalf("%q", got)
			}
		}
	}
}

func TestEmitJSONValue(t *testing.T) {
	o := NewObject()
	o.Set("x", Undefined)
	o.Set("y", NewValue([]Value{Undefined}))
	got, err := EmitJSONValue(NewValue(o), 0)
	if err != nil || got != "{\n  \"y\": [\n    null\n  ]\n}" {
		t.Fatalf("%q %v", got, err)
	}
	shared := NewObject()
	o = NewObject()
	o.Set("a", NewValue(shared))
	o.Set("b", NewValue(shared))
	if got, err := EmitJSONValue(NewValue(o), 0); err != nil || got != "{\n  \"a\": {},\n  \"b\": {}\n}" {
		t.Fatal(got, err)
	}
	shared.Set("self", NewValue(shared))
	if _, err := EmitJSONValue(NewValue(o), 0); err == nil || !strings.Contains(err.Error(), "Converting circular structure to JSON") {
		t.Fatal(err)
	}
	if _, err := EmitJSONValue(NewValue(BigInt("1")), 0); err == nil || !strings.Contains(err.Error(), "Do not know how to serialize a BigInt") {
		t.Fatal(err)
	}
}

func TestEmitJSONSparseAndToJSON(t *testing.T) {
	props := NewObject()
	props.DefineOwn("toJSON", NewValue(JSONCallable(func(key string) (Value, error) { return NewValue("converted:" + key), nil })))
	arr := Value{Kind: Array, Data: &SparseArray{Length: 3, Elements: map[int]Value{1: Undefined, 2: NewValue("x")}}}
	root := NewObject()
	root.Set("array", arr)
	root.Set("child", NewValue(props))
	got, err := EmitJSONValue(NewValue(root), 0)
	want := "{\n  \"array\": [\n    null,\n    null,\n    \"x\"\n  ],\n  \"child\": \"converted:child\"\n}"
	if err != nil || got != want {
		t.Fatalf("%q %v", got, err)
	}
	arr.Data.(*SparseArray).Properties = NewObject()
	arr.Data.(*SparseArray).Properties.DefineOwn("toJSON", NewValue(JSONCallable(func(key string) (Value, error) { return NewValue("array:" + key), nil })))
	root.Set("array", arr)
	got, err = EmitJSONValue(NewValue(root), 0)
	if err != nil || got != "{\n  \"array\": \"array:array\",\n  \"child\": \"converted:child\"\n}" {
		t.Fatalf("%q %v", got, err)
	}
}

func TestJSONStringify(t *testing.T) {
	o := NewObject()
	if got, err := JSONStringify(NewValue(o)); err != nil || got != "{}" {
		t.Fatalf("%q %v", got, err)
	}
	inner := NewObject()
	inner.Set("x", Undefined)
	inner.Set("y", NewValue([]Value{Undefined}))
	o.Set("a", NewValue(inner))
	if got, err := JSONStringify(NewValue(o)); err != nil || got != "{\n  \"a\": {\n    \"y\": [\n      null\n    ]\n  }\n}" {
		t.Fatalf("%q %v", got, err)
	}
}
