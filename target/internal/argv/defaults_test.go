package argv

import (
	"math"
	"testing"

	"theseus/license-checker/internal/jsvalue"
)

func TestClean(t *testing.T) {
	p := NewParser("/scan", nil, jsvalue.NewValue(false), nil)
	o := p.Clean([]string{"node", "cmd", "--json"})
	if v, _ := o.Get("json"); v != jsvalue.NewValue(true) {
		t.Fatal(v)
	}
	if _, ok := o.Get("argv"); ok {
		t.Fatal("argv retained")
	}
}

func TestDefaults(t *testing.T) {
	p := NewParser("/scan", nil, jsvalue.NewValue(false), nil)
	o := jsvalue.NewObject()
	if p.Defaults(o) != o {
		t.Fatal("identity")
	}
	for _, tt := range []struct {
		k string
		v any
	}{{"color", false}, {"start", "/scan"}, {"relativeLicensePath", false}, {"direct", math.Inf(1)}} {
		v, _ := o.Get(tt.k)
		if v != jsvalue.NewValue(tt.v) {
			t.Fatalf("%s %v", tt.k, v)
		}
	}
	o = jsvalue.NewObject()
	for _, tt := range []struct {
		k string
		v any
	}{{"color", true}, {"start", "/scan"}, {"direct", true}, {"json", true}} {
		o.Set(tt.k, jsvalue.NewValue(tt.v))
	}
	p.Defaults(o)
	if v, _ := o.Get("color"); v != jsvalue.NewValue(false) {
		t.Fatal(v)
	}
	if v, _ := o.Get("direct"); v != jsvalue.NewValue(0) {
		t.Fatal(v)
	}
	if v, _ := o.Get("relativeLicensePath"); v != jsvalue.NewValue(false) {
		t.Fatal(v)
	}
}

func TestDefaultsSourceCases(t *testing.T) {
	capability := jsvalue.NewValue(jsvalue.NewObject())
	p := NewParser("/scan", nil, capability, nil)
	p.ProcessArgs = []string{"node", "cmd"}
	if v, _ := p.Defaults(nil).Get("color"); v.Data != capability.Data {
		t.Fatal("TC-002 capability")
	}
	for _, tt := range []struct {
		name  string
		key   string
		value jsvalue.Value
	}{
		{"TC-003", "color", jsvalue.Undefined},
		{"TC-004", "direct", jsvalue.Undefined},
		{"TC-005", "direct", jsvalue.NewValue(true)},
		{"TC-006", "json", jsvalue.NewValue(true)},
		{"TC-007", "markdown", jsvalue.NewValue(true)},
		{"TC-008", "csv", jsvalue.NewValue(true)},
		{"TC-009", "summary", jsvalue.NewValue(true)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o := jsvalue.NewObject()
			o.Set("start", jsvalue.NewValue("/root"))
			o.Set(tt.key, tt.value)
			p.Defaults(o)
			if v, _ := o.Get("start"); v != jsvalue.NewValue("/root") {
				t.Fatal(v)
			}
			if tt.name == "TC-003" {
				if v, _ := o.Get("color"); v.Data != capability.Data {
					t.Fatal(v)
				}
			}
			if tt.name == "TC-004" {
				if v, _ := o.Get("direct"); v != jsvalue.NewValue(math.Inf(1)) {
					t.Fatal(v)
				}
			}
			if tt.name == "TC-005" {
				if v, _ := o.Get("direct"); v != jsvalue.NewValue(0) {
					t.Fatal(v)
				}
			}
		})
	}
}
