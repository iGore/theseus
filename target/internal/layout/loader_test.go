package layout

import (
	"os"
	"path/filepath"
	"reflect"
	"syscall"
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/localfs"
)

func TestReadErrorValue(t *testing.T) {
	for _, tc := range []struct {
		err        syscall.Errno
		code, desc string
		num        float64
	}{{syscall.ENOENT, "ENOENT", "no such file or directory", -2}, {syscall.EACCES, "EACCES", "permission denied", -13}, {syscall.EPERM, "EPERM", "operation not permitted", -1}} {
		p := "/audit/layout.json"
		v := ReadErrorValue(&os.PathError{Op: "open", Path: p, Err: tc.err}, p)
		m, _ := v.Object.Get("message")
		want := tc.code + ": " + tc.desc + ", open '" + p + "'"
		keys := v.Object.Keys()
		if m.Text != want || len(keys) != 4 || keys[0] != "errno" || keys[1] != "code" || keys[2] != "syscall" || keys[3] != "path" {
			t.Fatal(m, keys)
		}
		n, _ := v.Object.Get("errno")
		if n.Number != tc.num {
			t.Fatal(n)
		}
	}
}

func TestLoaderParseJSON(t *testing.T) {
	const correct = `{"name":"","version":"","description":"","licenses":"","licenseFile":"none","licenseText":"none","licenseModified":"no"}`
	const broken = "{\n\t\"name\": \"\",\n\t'version': \"\",\n\t\"description\": \"\",\n\t\"licenses\": \"\"\n\t\"licenseFile\": \"none\",\n\t\"licenseModified\": \"no\"\n"
	var reads []string
	l := Loader{ReadFile: func(path string) ([]byte, error) {
		reads = append(reads, path)
		switch path {
		case "correct":
			return []byte(correct), nil
		case "broken":
			return []byte(broken), nil
		case "unfinished":
			return []byte("{"), nil
		default:
			return nil, &os.PathError{Op: "open", Path: path, Err: syscall.ENOENT}
		}
	}}
	v := l.ParseJSON(jsvalue.String("correct"))
	for _, p := range []struct{ k, w string }{{"licenseModified", "no"}, {"licenseText", "none"}} {
		x, _ := v.Object.Get(p.k)
		if x.Text != p.w {
			t.Fatal(p, x)
		}
	}
	for _, tc := range []struct{ path, want string }{{"broken", "Unexpected token ' in JSON at position 16"}, {"unfinished", "Unexpected end of JSON input"}} {
		v = l.ParseJSON(jsvalue.String(tc.path))
		n, _ := v.Object.Get("name")
		m, _ := v.Object.Get("message")
		if v.Kind != jsvalue.ErrorKind || n.Text != "SyntaxError" || m.Text != tc.want || len(v.Object.Keys()) != 0 {
			t.Fatal(v)
		}
	}
	v = l.ParseJSON(jsvalue.String("./NotExitingFile.json"))
	code, _ := v.Object.Get("code")
	if code.Text != "ENOENT" {
		t.Fatal(v)
	}
	before := len(reads)
	v = l.ParseJSON(jsvalue.Null())
	m, _ := v.Object.Get("message")
	if v.Kind != jsvalue.ErrorKind || m.Text != "did not specify a path" || len(v.Object.Keys()) != 0 || len(reads) != before {
		t.Fatal(v)
	}
	v = l.ParseJSON(jsvalue.String(""))
	code, _ = v.Object.Get("code")
	if code.Text != "ENOENT" || reads[len(reads)-1] != "" {
		t.Fatal(v, reads)
	}
}

func TestLoaderApply(t *testing.T) {
	reads := 0
	l := Loader{ReadFile: func(path string) ([]byte, error) {
		reads++
		if path == "/null" {
			return []byte("null"), nil
		}
		return nil, &os.PathError{Op: "open", Path: path, Err: syscall.ENOENT}
	}}
	obj := jsvalue.NewObject()
	obj.Set("name", jsvalue.String("old"))
	existing := jsvalue.ObjectValue(obj)
	if got := l.Apply(jsvalue.String(""), existing); got.Object != obj || reads != 0 {
		t.Fatal(got, reads)
	}
	if got := l.Apply(jsvalue.Undefined(), jsvalue.Undefined()); got.Kind != jsvalue.UndefinedKind || reads != 0 {
		t.Fatal(got, reads)
	}
	got := l.Apply(jsvalue.String("/audit/missing.json"), existing)
	code, _ := got.Object.Get("code")
	if got.Kind != jsvalue.ErrorKind || code.Text != "ENOENT" || reads != 1 {
		t.Fatal(got, reads)
	}
	if got = l.Apply(jsvalue.String("/null"), existing); got.Kind != jsvalue.NullKind || reads != 2 {
		t.Fatal(got, reads)
	}
}

func TestRecordingConsumerBoundary(t *testing.T) {
	const recordsJSON = `[{"name":"demo","version":"1.0.0","license":"MIT"},{"name":"abbrev","version":"1.0.9","license":"ISC","description":"Like ruby's abbrev module, but in js"}]`
	const schema = `{"name":"<<Default Name>>","description":"<<Default Description>>","pewpew":"<<Should Never be set>>"}`
	records := jsvalue.ParseJSON([]byte(recordsJSON))
	original := jsvalue.ParseJSON([]byte(recordsJSON))
	l := Loader{ReadFile: func(path string) ([]byte, error) {
		if path == "/audit/custom-d.json" {
			return []byte(schema), nil
		}
		return []byte(path), nil
	}}
	var capturedRecords, capturedSchema jsvalue.Value
	consumer := func(r, s jsvalue.Value) { capturedRecords, capturedSchema = r, s }
	consumer(records, l.Apply(jsvalue.String("/audit/custom-d.json"), jsvalue.Undefined()))
	if !reflect.DeepEqual(capturedRecords, original) {
		t.Fatal(capturedRecords)
	}
	keys := []string{"name", "description", "pewpew"}
	values := []string{"<<Default Name>>", "<<Default Description>>", "<<Should Never be set>>"}
	if !reflect.DeepEqual(capturedSchema.Object.Keys(), keys) {
		t.Fatal(capturedSchema)
	}
	for i, k := range keys {
		v, _ := capturedSchema.Object.Get(k)
		if v.Text != values[i] {
			t.Fatal(k, v)
		}
	}
	for _, tc := range []struct {
		input string
		want  jsvalue.Value
	}{{"null", jsvalue.Null()}, {`["x","y"]`, jsvalue.Array([]jsvalue.Value{jsvalue.String("x"), jsvalue.String("y")})}, {`"ab"`, jsvalue.String("ab")}, {"42", jsvalue.Number(42)}} {
		got := l.Apply(jsvalue.String(tc.input), jsvalue.Undefined())
		if !reflect.DeepEqual(got, tc.want) {
			t.Fatal(tc.input, got)
		}
	}
}

func TestLoaderDeniedOpen(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root may bypass file permissions")
	}
	path := filepath.Join(t.TempDir(), "denied.json")
	if err := os.WriteFile(path, []byte("{}"), 0000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0600) })
	l := Loader{ReadFile: os.ReadFile}
	v := l.ParseJSON(jsvalue.String(path))
	if v.Kind != jsvalue.ErrorKind {
		t.Fatalf("expected denied-open error, got %#v", v)
	}
	code, _ := v.Object.Get("code")
	errno, _ := v.Object.Get("errno")
	msg, _ := v.Object.Get("message")
	op, _ := v.Object.Get("syscall")
	pathValue, _ := v.Object.Get("path")
	want := "EACCES: permission denied, open '" + path + "'"
	if code.Text != "EACCES" || errno.Number != -13 || op.Text != "open" || pathValue.Text != path || msg.Text != want || !reflect.DeepEqual(v.Object.Keys(), []string{"errno", "code", "syscall", "path"}) {
		t.Fatal(v, msg)
	}
}

func TestDirectoryReadError(t *testing.T) {
	dir := t.TempDir()
	loader := Loader{ReadFile: (localfs.OS{}).ReadFile}
	cases := []struct {
		name  string
		value jsvalue.Value
	}{{"actual", loader.ParseJSON(jsvalue.String(dir))}, {"injected", ReadErrorValue(&os.PathError{Op: "read", Path: "/audit/layout.json", Err: syscall.EISDIR}, "/audit/layout.json")}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v := tc.value
			if v.Kind != jsvalue.ErrorKind || !jsvalue.Truthy(v) {
				t.Fatalf("%+v", v)
			}
			code, _ := v.Object.Get("code")
			op, _ := v.Object.Get("syscall")
			if code.Text != "EISDIR" || op.Text != "read" {
				t.Fatalf("code=%q op=%q", code.Text, op.Text)
			}
		})
	}
}

func TestLoaderNotDirectory(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(file, "child")
	l := Loader{ReadFile: (localfs.OS{}).ReadFile}
	v := l.ParseJSON(jsvalue.String(path))
	if v.Kind != jsvalue.ErrorKind || !jsvalue.Truthy(v) {
		t.Fatalf("expected truthy error: %#v", v)
	}
	wantKeys := []string{"errno", "code", "syscall", "path"}
	if got := v.Object.Keys(); !reflect.DeepEqual(got, wantKeys) {
		t.Fatalf("keys: %v", got)
	}
	want := []jsvalue.Value{jsvalue.Number(-20), jsvalue.String("ENOTDIR"), jsvalue.String("open"), jsvalue.String(path)}
	for i, key := range wantKeys {
		got, ok := v.Object.Get(key)
		if !ok || !reflect.DeepEqual(got, want[i]) {
			t.Errorf("%s: got %#v want %#v", key, got, want[i])
		}
	}
}
