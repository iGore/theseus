package argv

import (
	"reflect"
	"testing"
	"theseus/license-checker/internal/jsvalue"
)

func TestRawWorkedTraces(t *testing.T) {
	array := []jsvalue.Value{jsvalue.NewValue(true), jsvalue.NewValue(false), jsvalue.NewValue(nil), jsvalue.NewValue(false), jsvalue.NewValue("007"), jsvalue.NewValue(""), jsvalue.NewValue("hello=world")}
	tests := []struct {
		in, cooked, remain []string
		data               map[string]any
	}{
		{[]string{}, []string{}, []string{}, map[string]any{}},
		{[]string{"-hv=false", "pos", "---", "--json"}, []string{"--help", "--version", "false", "pos", "--", "--json"}, []string{"pos", "--json"}, map[string]any{"help": true, "version": false}},
		{[]string{"--hv", "--no-h", "--no-v", "--No-no-JSON", "--j"}, []string{"--help", "--version", "--no-h", "--no-v", "--No-no-JSON", "--j"}, []string{}, map[string]any{"help": false, "version": false, "JSON": true, "json": true}},
		{[]string{"--p", "--pr", "--pa=a", "--cs", "--csv", "--csvC=x", "--excludeP", "--excludePr"}, []string{"--p", "--pr", "--pa", "a", "--cs", "--csv", "--csvC", "x", "--excludeP", "--excludePr"}, []string{}, map[string]any{"p": true, "production": true, "packages": "a", "cs": true, "csv": true, "csvComponentPrefix": "x", "excludeP": true, "excludePrivatePackages": true}},
		{[]string{"--x", "--x= false ", "--x=null", "--no-x", "--x=007", "--x=", "--x=hello=world"}, []string{"--x", "--x", " false ", "--x", "null", "--no-x", "--x", "007", "--x", "", "--x", "hello=world"}, []string{}, map[string]any{"x": array}},
		{[]string{"--json", "--no-json", "--json=0", "--unknown", " false "}, []string{"--json", "--no-json", "--json", "0", "--unknown", " false "}, []string{"0", " false "}, map[string]any{"json": true, "unknown": true}},
		{[]string{"--start", "--json", "--packages=-x", "--no-exclude", "--start", "---", "--csv"}, []string{"--start", "--json", "--packages", "-x", "--no-exclude", "--start", "--", "--csv"}, []string{"--csv"}, map[string]any{"start": "true", "json": true, "packages": "", "x": true, "exclude": "false"}},
		{[]string{"--out=", "--files", "~/licenses", "--customPath", "null"}, []string{"--out", "", "--files", "~/licenses", "--customPath", "null"}, []string{}, map[string]any{"out": "/scan", "files": "/home/analyst/licenses", "customPath": "/scan/null"}},
		{[]string{"--out", "--json", "--no-files", "--customPath", "--", "tail"}, []string{"--out", "--json", "--no-files", "--customPath", "--", "tail"}, []string{"tail"}, map[string]any{"out": "/scan/--json", "files": "/scan/false"}},
		{[]string{"--out", "report", "--out"}, []string{"--out", "report", "--out"}, []string{}, map[string]any{}},
		{[]string{"--customFormat", "--json", "--customFormat={}", "--csv"}, []string{"--customFormat", "--json", "--customFormat", "{}", "--csv"}, []string{}, map[string]any{"csv": true}},
		{[]string{"--x=--", "after"}, []string{"--x", "--", "after"}, []string{"after"}, map[string]any{"x": true}},
		{[]string{"--start", "/scan", "--json", "--relativeLicensePath", "--customPath", "/scan/format.json"}, []string{"--start", "/scan", "--json", "--relativeLicensePath", "--customPath", "/scan/format.json"}, []string{}, map[string]any{"start": "/scan", "json": true, "relativeLicensePath": true, "customPath": "/scan/format.json"}},
	}
	for _, tt := range tests {
		p := NewParser("/scan", func() string { return "/home/analyst" }, jsvalue.NewValue(false), nil)
		r := p.Raw(append([]string{"node", "cmd"}, tt.in...))
		if !reflect.DeepEqual(r.Original, tt.in) || !reflect.DeepEqual(r.Cooked, tt.cooked) || !reflect.DeepEqual(r.Remain, tt.remain) {
			t.Fatalf("%v: original=%v cooked=%v remain=%v", tt.in, r.Original, r.Cooked, r.Remain)
		}
		if len(r.Data.OwnKeys()) != len(tt.data)+1 {
			t.Fatalf("%v: keys %v", tt.in, r.Data.OwnKeys())
		}
		for k, w := range tt.data {
			v, ok := r.Data.Get(k)
			if !ok || !reflect.DeepEqual(v, jsvalue.NewValue(w)) {
				t.Fatalf("%v %s: %#v != %#v", tt.in, k, v, w)
			}
		}
		meta, _ := r.Data.Get("argv")
		m := meta.Data.(*jsvalue.Object)
		for _, a := range []struct {
			k string
			v []string
		}{{"original", tt.in}, {"cooked", tt.cooked}, {"remain", tt.remain}} {
			got, _ := m.Get(a.k)
			want := make([]jsvalue.Value, len(a.v))
			for i, s := range a.v {
				want[i] = jsvalue.NewValue(s)
			}
			if !reflect.DeepEqual(got, jsvalue.NewValue(want)) {
				t.Fatalf("%v meta %s: %#v", tt.in, a.k, got)
			}
		}
	}
}
