package jsvalue

import (
	"strings"
	"testing"
)

const broken = "{\n\t\"name\": \"\",\n\t'version': \"\",\n\t\"description\": \"\",\n\t\"licenses\": \"\"\n\t\"licenseFile\": \"none\",\n\t\"licenseModified\": \"no\"\n"

func msg(v Value) string { x, _ := v.Object.Get("message"); return x.Text }
func TestJSONSyntaxError(t *testing.T) {
	for _, tc := range []struct {
		s      string
		offset int
		want   string
	}{{broken, 16, "Unexpected token ' in JSON at position 16"}, {"{", 1, "Unexpected end of JSON input"}} {
		v := JSONSyntaxError([]byte(tc.s), tc.offset)
		if v.Kind != ErrorKind || msg(v) != tc.want || len(v.Object.Keys()) != 0 {
			t.Fatal(v)
		}
	}
}
func TestJSONTokens(t *testing.T) {
	ts, e := JSONTokens([]byte(`["x",42,false,null]`))
	if e.Kind != UndefinedKind || len(ts) != 6 || ts[0].Delimiter != '[' || ts[1].Value.Text != "x" || ts[2].Value.Number != 42 || ts[3].Value.Kind != BooleanKind || ts[4].Value.Kind != NullKind || ts[5].Delimiter != ']' {
		t.Fatal(ts, e)
	}
	for _, s := range []string{`{} {}`, broken} {
		_, e = JSONTokens([]byte(s))
		if e.Kind != ErrorKind {
			t.Fatal(e)
		}
		if s == broken && msg(e) != "Unexpected token ' in JSON at position 16" {
			t.Fatal(msg(e))
		}
	}
}
func TestParseJSONValue(t *testing.T) {
	ts, _ := JSONTokens([]byte(`{"z":1,"2":"two","1":"one","a":false,"z":3}`))
	p := 0
	v := parseJSONValue(ts, &p)
	keys := v.Object.Keys()
	if len(keys) != 4 || keys[0] != "1" || keys[1] != "2" || keys[2] != "z" || keys[3] != "a" {
		t.Fatal(keys)
	}
	z, _ := v.Object.Get("z")
	if z.Number != 3 {
		t.Fatal(z)
	}
	ts, _ = JSONTokens([]byte(`["x","y"]`))
	p = 0
	v = parseJSONValue(ts, &p)
	if len(v.Array) != 2 || v.Array[0].Text != "x" || v.Array[1].Text != "y" {
		t.Fatal(v)
	}
}
func TestParseJSON(t *testing.T) {
	v := ParseJSON([]byte(`{"name":"","version":"","description":"","licenses":"","licenseFile":"none","licenseText":"none","licenseModified":"no"}`))
	a, _ := v.Object.Get("licenseModified")
	b, _ := v.Object.Get("licenseText")
	if a.Text != "no" || b.Text != "none" {
		t.Fatal(v)
	}
	for _, tc := range []struct {
		s string
		k Kind
	}{{"null", NullKind}, {"false", BooleanKind}, {`"ab"`, StringKind}, {"42", NumberKind}, {"{", ErrorKind}} {
		v = ParseJSON([]byte(tc.s))
		if v.Kind != tc.k {
			t.Fatal(tc, v)
		}
		if tc.s == "{" && msg(v) != "Unexpected end of JSON input" {
			t.Fatal(msg(v))
		}
	}
}
func TestRealisticLayout(t *testing.T) {
	v := ParseJSON([]byte(`{"name":"none","description":"n/a","licenseModified":"no","path":false,"licenseText":"none","copyright":"none"}`))
	keys := []string{"name", "description", "licenseModified", "path", "licenseText", "copyright"}
	values := []Value{String("none"), String("n/a"), String("no"), Bool(false), String("none"), String("none")}
	got := v.Object.Keys()
	if len(got) != len(keys) {
		t.Fatal(got)
	}
	for i, k := range keys {
		x, _ := v.Object.Get(k)
		if got[i] != k || x.Kind != values[i].Kind || x.Text != values[i].Text || x.Boolean != values[i].Boolean {
			t.Fatal(i, x, got)
		}
	}
}

func TestDeepJSON(t *testing.T) {
	const depth = 10001
	input := strings.Repeat("[", depth) + "0" + strings.Repeat("]", depth)
	tokens, syntax := JSONTokens([]byte(input))
	if syntax.Kind != UndefinedKind || len(tokens) != 2*depth+1 {
		t.Fatalf("tokens=%d syntax=%+v message=%s", len(tokens), syntax, msg(syntax))
	}
	for i := 0; i < depth; i++ {
		if tokens[i].Delimiter != '[' || tokens[depth+1+i].Delimiter != ']' {
			t.Fatal(i)
		}
	}
	if tokens[depth].Value.Kind != NumberKind || tokens[depth].Value.Number != 0 {
		t.Fatal(tokens[depth])
	}
	value := ParseJSON([]byte(input))
	for i := 0; i < depth; i++ {
		if value.Kind != ArrayKind || len(value.Array) != 1 {
			t.Fatalf("depth %d: %+v", i, value)
		}
		value = value.Array[0]
	}
	if value.Kind != NumberKind || value.Number != 0 {
		t.Fatal(value)
	}
	_, syntax = JSONTokens([]byte(input[:len(input)-1]))
	if syntax.Kind != ErrorKind {
		t.Fatalf("incomplete: %+v", syntax)
	}
}
