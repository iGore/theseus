package report

import (
	"encoding/json"
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func TestJSONStringLiteralEscapes(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{`\u2028`, `"\\u2028"`},
		{`\u2029`, `"\\u2029"`},
		{"\u2028", "\"\u2028\""},
		{"\u2029", "\"\u2029\""},
	} {
		if got := jsonString(tc.input); got != tc.want {
			t.Fatalf("%q -> %q want %q", tc.input, got, tc.want)
		}
	}
	for _, s := range []string{`\u2028`, `\u2029`, "\u2028", "\u2029"} {
		got := jsonString(s)
		var decoded string
		if err := json.Unmarshal([]byte(got), &decoded); err != nil || decoded != s {
			t.Fatalf("%q -> %q -> %q: %v", s, got, decoded, err)
		}
		if (s == "\u2028" || s == "\u2029") && got != "\""+s+"\"" {
			t.Fatal(got)
		}
	}
}

func TestJSONStringJS(t *testing.T) {
	if got := jsonString("<>&\n\"\u2028"); got != "\"<>&\\n\\\"\u2028\"" {
		t.Fatalf("%q", got)
	}
}

func TestRenderJSON(t *testing.T) {
	rs := []records.Record{{ID: "app@1.0.0", Fields: []records.Field{{Key: "licenses", Value: "MIT"}, {Key: "description", Value: "Root application"}, {Key: "audit", Value: "unset"}, {Key: "licenseModified", Value: "no"}, {Key: "path", Value: "/scan"}}}}
	want := "{\n  \"app@1.0.0\": {\n    \"licenses\": \"MIT\",\n    \"description\": \"Root application\",\n    \"audit\": \"unset\",\n    \"licenseModified\": \"no\",\n    \"path\": \"/scan\"\n  }\n}\n"
	got, err := RenderJSON(rs)
	if err != nil || got != want {
		t.Fatalf("%q %v", got, err)
	}
	rs = []records.Record{{ID: "escape", Fields: []records.Field{{Key: "omit", Value: jsvalue.Undefined}, {Key: "arr", Value: []any{"a", false, nil}}, {Key: "text", Value: "<\"&\n"}}}}
	want = "{\n  \"escape\": {\n    \"arr\": [\n      \"a\",\n      false,\n      null\n    ],\n    \"text\": \"<\\\"&\\n\"\n  }\n}\n"
	got, err = RenderJSON(rs)
	if err != nil || got != want {
		t.Fatalf("%q %v", got, err)
	}
}

func TestRenderJSONCycle(t *testing.T) {
	o := jsvalue.NewObject()
	o.Set("self", jsvalue.NewValue(o))
	got, err := RenderJSON([]records.Record{{ID: "a", Fields: []records.Field{{Key: "x", Value: o}}}})
	if got != "" || err == nil || err.Error() != "TypeError: Converting circular structure to JSON" {
		t.Fatalf("%q %v", got, err)
	}
}

func TestRenderJSONUndefinedArray(t *testing.T) {
	rs := []records.Record{{ID: "x", Fields: []records.Field{{Key: "arr", Value: []any{Undefined{}, jsvalue.Undefined}}}}}
	got, err := RenderJSON(rs)
	want := "{\n  \"x\": {\n    \"arr\": [\n      null,\n      null\n    ]\n  }\n}\n"
	if err != nil || got != want {
		t.Fatalf("%q %v", got, err)
	}
}
