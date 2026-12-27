package customfmt

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"theseus/license-checker/internal/jsvalue"
)

func TestParseJSONNativeReadMetadata(t *testing.T) {
	dir := t.TempDir()
	for _, tt := range []struct {
		path  string
		code  string
		errno float64
	}{
		{filepath.Join(dir, "missing"), "ENOENT", -2},
		{filepath.Join(dir, strings.Repeat("x", 300)), "ENAMETOOLONG", -63},
	} {
		v := New(os.ReadFile).ParseJSON(jsvalue.NewValue(tt.path))
		o := v.Data.(*jsvalue.Object)
		for key, want := range map[string]any{"code": tt.code, "syscall": "open", "path": tt.path, "errno": tt.errno} {
			got, ok := o.Get(key)
			if !ok || got.Data != want {
				t.Fatalf("%s: got %v want %v", key, got, want)
			}
		}
	}
}

func TestSelectFormat(t *testing.T) {
	const fixture = "{\"description\":\"n/a\",\"audit\":\"unset\",\"licenseModified\":\"no\",\"publisher\":false}\n"
	calls := 0
	loader := New(func(path string) ([]byte, error) {
		calls++
		if path == "null" {
			return []byte("null"), nil
		}
		return []byte(fixture), nil
	})
	old := jsvalue.NewObject()
	old.Set("audit", jsvalue.NewValue("old"))
	options := jsvalue.NewObject()
	options.Set("customPath", jsvalue.NewValue("format"))
	options.Set("customFormat", jsvalue.NewValue(old))
	got, ok := loader.SelectFormat(options)
	stored, present := options.Get("customFormat")
	if !ok || !present || got.Data != stored.Data || got.Data == old || calls != 1 {
		t.Fatal(got, stored, calls)
	}
	obj := got.Data.(*jsvalue.Object)
	if !reflect.DeepEqual(obj.OwnKeys(), []string{"description", "audit", "licenseModified", "publisher"}) {
		t.Fatal(obj.OwnKeys())
	}
	for key, want := range map[string]any{"description": "n/a", "audit": "unset", "licenseModified": "no", "publisher": false} {
		v, exists := obj.Get(key)
		if !exists || v.Data != want {
			t.Fatal(key, v)
		}
	}
	options.Set("customPath", jsvalue.NewValue(""))
	options.Set("customFormat", jsvalue.NewValue(old))
	got, ok = loader.SelectFormat(options)
	if !ok || got.Data != old || calls != 1 {
		t.Fatal(got, calls)
	}
	empty := jsvalue.NewObject()
	got, ok = loader.SelectFormat(empty)
	if ok || got.Kind != jsvalue.UndefinedKind || calls != 1 {
		t.Fatal(got, ok, calls)
	}
	options.Set("customPath", jsvalue.NewValue("null"))
	got, ok = loader.SelectFormat(options)
	stored, present = options.Get("customFormat")
	if !ok || !present || got.Kind != jsvalue.Null || stored.Kind != jsvalue.Null {
		t.Fatal(got, stored)
	}
}

func TestParseJSON(t *testing.T) {
	const correct = "{\n\t\"name\": \"\",\n\t\"version\": \"\",\n\t\"description\": \"\",\n\t\"licenses\": \"\",\n\t\"licenseFile\": \"none\",\n\t\"licenseText\": \"none\",\n\t\"licenseModified\": \"no\"\n}\n"
	const broken = "{\n\t\"name\": \"\",\n\t'version': \"\",\n\t\"description\": \"\",\n\t\"licenses\": \"\"\n\t\"licenseFile\": \"none\",\n\t\"licenseModified\": \"no\"\n"
	files := map[string]string{"correct": correct, "broken": broken, "": `{"description":"n/a","audit":"unset","licenseModified":"no","publisher":false}`, "array": `["x",false]`, "number": `42`, "string": `"x"`, "false": `false`, "null": `null`}
	calls := 0
	last := ""
	l := New(func(path string) ([]byte, error) {
		calls++
		last = path
		if s, ok := files[path]; ok {
			return []byte(s), nil
		}
		return nil, &os.PathError{Op: "open", Path: path, Err: syscall.ENOENT}
	})
	a := l.ParseJSON(jsvalue.NewValue(nil))
	b := l.ParseJSON(jsvalue.NewValue(nil))
	if calls != 0 || a.Data == b.Data {
		t.Fatal(calls, a, b)
	}
	msg, _ := a.Data.(*jsvalue.Object).Get("message")
	if msg.Data != "did not specify a path" {
		t.Fatal(msg)
	}
	v := l.ParseJSON(jsvalue.NewValue("correct"))
	o := v.Data.(*jsvalue.Object)
	for k, w := range map[string]string{"licenseModified": "no", "licenseText": "none"} {
		x, _ := o.Get(k)
		if x.Data != w {
			t.Fatal(k, x)
		}
	}
	v = l.ParseJSON(jsvalue.NewValue("broken"))
	name, _ := v.Data.(*jsvalue.Object).Get("name")
	if name.Data != "SyntaxError" {
		t.Fatal(name)
	}
	v = l.ParseJSON(jsvalue.NewValue("./NotExitingFile.json"))
	code, _ := v.Data.(*jsvalue.Object).Get("code")
	if code.Data != "ENOENT" {
		t.Fatal(code)
	}
	v = l.ParseJSON(jsvalue.NewValue(""))
	if last != "" {
		t.Fatal(last)
	}
	o = v.Data.(*jsvalue.Object)
	if !reflect.DeepEqual(o.OwnKeys(), []string{"description", "audit", "licenseModified", "publisher"}) {
		t.Fatal(o.OwnKeys())
	}
	for k, want := range map[string]any{"description": "n/a", "audit": "unset", "licenseModified": "no", "publisher": false} {
		got, ok := o.Get(k)
		if !ok || got.Data != want {
			t.Fatal(k, got)
		}
	}
	for _, tc := range []struct {
		path string
		want jsvalue.Value
	}{{"array", jsvalue.NewValue([]jsvalue.Value{jsvalue.NewValue("x"), jsvalue.NewValue(false)})}, {"number", jsvalue.NewValue(42)}, {"string", jsvalue.NewValue("x")}, {"false", jsvalue.NewValue(false)}, {"null", jsvalue.NewValue(nil)}} {
		if v := l.ParseJSON(jsvalue.NewValue(tc.path)); !reflect.DeepEqual(v, tc.want) {
			t.Fatal(tc.path, v)
		}
	}
}

func TestNew(t *testing.T) {
	calls := 0
	reader := func(string) ([]byte, error) { calls++; return nil, nil }
	l := New(reader)
	if l == nil || calls != 0 {
		t.Fatal(l, calls)
	}
	_, _ = l.readFile("x")
	if calls != 1 {
		t.Fatal(calls)
	}
}
