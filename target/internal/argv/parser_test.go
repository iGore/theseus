package argv

import (
	"reflect"
	"testing"

	"theseus/license-checker/internal/jsvalue"
)

func TestParseTokens(t *testing.T) {
	p := NewParser("/scan", func() string { return "/home/analyst" }, jsvalue.NewValue(false), nil)
	r := p.ParseTokens([]string{"-hv=false", "pos", "---", "--json"})
	if !reflect.DeepEqual(r.Cooked, []string{"--help", "--version", "false", "pos", "--", "--json"}) || !reflect.DeepEqual(r.Remain, []string{"pos", "--json"}) {
		t.Fatalf("%v %v", r.Cooked, r.Remain)
	}
	for _, tt := range []struct {
		k string
		v any
	}{{"help", true}, {"version", false}} {
		v, _ := r.Data.Get(tt.k)
		if v != jsvalue.NewValue(tt.v) {
			t.Fatalf("%s %v", tt.k, v)
		}
	}
	r = p.ParseTokens([]string{"--out", "--json"})
	if v, _ := r.Data.Get("out"); v != jsvalue.NewValue("--json") {
		t.Fatal(v)
	}
	if _, ok := r.Data.Get("json"); ok {
		t.Fatal("consumed flag parsed")
	}
	r = p.ParseTokens([]string{"--x", "--x= false ", "--x=null", "--no-x", "--x=007", "--x=", "--x=hello=world"})
	CleanValues(r.Data, Context{CWD: "/scan"})
	v, _ := r.Data.Get("x")
	want := []jsvalue.Value{jsvalue.NewValue(true), jsvalue.NewValue(false), jsvalue.NewValue(nil), jsvalue.NewValue(false), jsvalue.NewValue("007"), jsvalue.NewValue(""), jsvalue.NewValue("hello=world")}
	if !reflect.DeepEqual(v.Data, want) {
		t.Fatalf("%v", v.Data)
	}
	r = p.ParseTokens([]string{"--start", "/scan", "--json", "--relativeLicensePath", "--customPath", "/scan/format.json"})
	for _, tt := range []struct {
		k string
		v any
	}{{"start", "/scan"}, {"json", true}, {"relativeLicensePath", true}, {"customPath", "/scan/format.json"}} {
		got, _ := r.Data.Get(tt.k)
		if got != jsvalue.NewValue(tt.v) {
			t.Fatalf("%s %v", tt.k, got)
		}
	}
}

func TestTokenWorkedTraces(t *testing.T) {
	tests := []struct {
		in     []string
		want   map[string]any
		remain []string
	}{
		{[]string{}, map[string]any{}, []string{}},
		{[]string{"--hv", "--no-h", "--no-v", "--No-no-JSON", "--j"}, map[string]any{"help": false, "version": false, "JSON": true, "json": true}, []string{}},
		{[]string{"--p", "--pr", "--pa=a", "--cs", "--csv", "--csvC=x", "--excludeP", "--excludePr"}, map[string]any{"p": true, "production": true, "packages": "a", "cs": true, "csv": true, "csvComponentPrefix": "x", "excludeP": true, "excludePrivatePackages": true}, []string{}},
		{[]string{"--json", "--no-json", "--json=0", "--unknown", " false "}, map[string]any{"json": true, "unknown": true}, []string{"0", " false "}},
		{[]string{"--start", "--json", "--packages=-x", "--no-exclude", "--start", "---", "--csv"}, map[string]any{"start": "true", "json": true, "packages": "", "x": true, "exclude": "false"}, []string{"--csv"}},
		{[]string{"--out=", "--files", "~/licenses", "--customPath", "null"}, map[string]any{"out": "/scan", "files": "/home/analyst/licenses", "customPath": "/scan/null"}, []string{}},
		{[]string{"--out", "--json", "--no-files", "--customPath", "--", "tail"}, map[string]any{"out": "/scan/--json", "files": "/scan/false"}, []string{"tail"}},
		{[]string{"--out", "report", "--out"}, map[string]any{}, []string{}},
		{[]string{"--customFormat", "--json", "--customFormat={}", "--csv"}, map[string]any{"csv": true}, []string{}},
		{[]string{"--x=--", "after"}, map[string]any{"x": true}, []string{"after"}},
	}
	for _, tt := range tests {
		p := NewParser("/scan", func() string { return "/home/analyst" }, jsvalue.NewValue(false), nil)
		r := p.ParseTokens(tt.in)
		CleanValues(r.Data, Context{CWD: "/scan", Home: func() string { return "/home/analyst" }})
		if !reflect.DeepEqual(r.Remain, tt.remain) || len(r.Data.OwnKeys()) != len(tt.want) {
			t.Fatalf("%v: remain %v keys %v", tt.in, r.Remain, r.Data.OwnKeys())
		}
		for k, w := range tt.want {
			got, ok := r.Data.Get(k)
			if !ok || !reflect.DeepEqual(got, jsvalue.NewValue(w)) {
				t.Fatalf("%v: %s=%v want %v", tt.in, k, got, w)
			}
		}
	}
}

func TestTokenDebugCalls(t *testing.T) {
	var calls []string
	p := NewParser("/scan", nil, jsvalue.NewValue(false), func(args ...any) {
		if s, ok := args[0].(string); ok {
			calls = append(calls, s)
		}
	})
	p.ParseTokens([]string{"-hv=false", "pos", "---", "--json"})
	want := []string{"parse", "arg", "shorthand singles", "arg=%j shRes=%j", "-hv", "arg", "arg=%j shRes=%j", "arg", "arg=%j shRes=%j", "arg", "arg"}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("calls: %v", calls)
	}
}

func TestRaw(t *testing.T) {
	p := NewParser("/fixture", func() string { return "/home" }, jsvalue.NewValue(false), nil)
	p.ProcessArgs = []string{"/node", "/runner", "--json"}
	input := []string{"/node", "/runner", "./tests/test.js", "--customPath", "./customFormatExample.json"}
	r := p.Raw(input)
	if v, _ := r.Data.Get("customPath"); v != jsvalue.NewValue("/fixture/customFormatExample.json") {
		t.Fatal(v)
	}
	if !reflect.DeepEqual(r.Remain, []string{"./tests/test.js"}) || !reflect.DeepEqual(r.Cooked, input[2:]) || !reflect.DeepEqual(r.Original, input[2:]) {
		t.Fatalf("%+v", r)
	}
	if _, ok := p.Raw(nil).Data.Get("json"); !ok {
		t.Fatal("missing process args")
	}
	if _, ok := p.Raw([]string{}).Data.Get("json"); ok {
		t.Fatal("empty vector used process args")
	}
	if _, ok := r.Data.Get("argv"); !ok {
		t.Fatal("metadata missing")
	}
	metaValue, _ := r.Data.Get("argv")
	meta := metaValue.Data.(*jsvalue.Object)
	method, ok := meta.Get("toString")
	if !ok {
		t.Fatal("missing metadata toString")
	}
	f, ok := method.Data.(func(*jsvalue.Object) string)
	if !ok || f(meta) != `"./tests/test.js" "--customPath" "./customFormatExample.json"` {
		t.Fatal("metadata toString")
	}
	if !reflect.DeepEqual(meta.OwnKeys(), []string{"remain", "cooked", "original"}) {
		t.Fatal(meta.OwnKeys())
	}
}

func TestRawToStringUsesCurrentOriginal(t *testing.T) {
	p := NewParser("/scan", nil, jsvalue.NewValue(false), nil)
	r := p.Raw([]string{"node", "cmd", "-hv=false", "pos", "---", "--json"})
	if !reflect.DeepEqual(r.Remain, []string{"pos", "--json"}) || !reflect.DeepEqual(r.Cooked, []string{"--help", "--version", "false", "pos", "--", "--json"}) || !reflect.DeepEqual(r.Original, []string{"-hv=false", "pos", "---", "--json"}) {
		t.Fatalf("%+v", r)
	}
	v, _ := r.Data.Get("argv")
	meta := v.Data.(*jsvalue.Object)
	method, _ := meta.Get("toString")
	f := method.Data.(func(*jsvalue.Object) string)
	if f(meta) != `"-hv=false" "pos" "---" "--json"` {
		t.Fatal(f(meta))
	}
	meta.Set("original", jsvalue.NewValue([]jsvalue.Value{jsvalue.NewValue("changed")}))
	if f(meta) != `"changed"` {
		t.Fatal(f(meta))
	}
}

func TestRawToStringExplicitReceiver(t *testing.T) {
	p := NewParser("/scan", nil, jsvalue.NewValue(false), nil)
	r := p.Raw([]string{"node", "cmd", "-hv=false", "pos", "---", "--json"})
	if !reflect.DeepEqual(r.Data.OwnKeys(), []string{"help", "version", "argv"}) {
		t.Fatal(r.Data.OwnKeys())
	}
	v, _ := r.Data.Get("argv")
	meta := v.Data.(*jsvalue.Object)
	method, _ := meta.Get("toString")
	f, ok := method.Data.(func(*jsvalue.Object) string)
	if !ok {
		t.Fatal("method does not accept a receiver")
	}
	other := jsvalue.NewObject()
	other.Set("original", jsvalue.NewValue([]jsvalue.Value{jsvalue.NewValue("other"), jsvalue.NewValue("x")}))
	if got := f(other); got != `"other" "x"` {
		t.Fatal(got)
	}
	other.Set("original", jsvalue.NewValue([]jsvalue.Value{jsvalue.NewValue("a\"b"), jsvalue.NewValue("line\nnext"), jsvalue.NewValue(`back\slash`)}))
	if got := f(other); got != `"a\"b" "line\nnext" "back\\slash"` {
		t.Fatal(got)
	}
}

func TestNewParser(t *testing.T) {
	called := false
	home := func() string { called = true; return "/home" }
	a := NewParser("/a", home, jsvalue.NewValue(false), nil)
	b := NewParser("/b", home, jsvalue.NewValue(true), func(...any) { called = true })
	if called || a.cwd != "/a" || b.cwd != "/b" || a.capability != jsvalue.NewValue(false) || b.capability != jsvalue.NewValue(true) || a.debug != nil || b.debug == nil {
		t.Fatal("constructor inputs")
	}
}
