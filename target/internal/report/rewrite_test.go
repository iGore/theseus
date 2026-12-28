package report

import (
	"bytes"
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
	"theseus/license-checker/internal/termstyle"
)

func TestRewrite(t *testing.T) {
	r := records.NewSet()
	r.Set("foo@1", jsvalue.NewObject())
	renderer := Renderer{Style: termstyle.State{Stdout: termstyle.Stream{Enabled: true, Level: 1}}}
	renderer.RewriteKeys(r, Options{Color: true})
	k := r.Keys()
	if len(k) != 1 || k[0] != "\x1b[34mfoo\x1b[39m\x1b[2m@\x1b[22m\x1b[32m1\x1b[39m" {
		t.Fatal(k)
	}
	r = records.NewSet()
	r.Set("foo@1", jsvalue.NewObject())
	Renderer{}.RewriteKeys(r, Options{Color: true})
	if len(r.Keys()) != 0 {
		t.Fatal(r.Keys())
	}
}
func TestRewriteScopedAndGates(t *testing.T) {
	r := records.NewSet()
	a := jsvalue.NewObject()
	a.Set("licenses", jsvalue.String("ISC"))
	b := jsvalue.NewObject()
	b.Set("licenses", jsvalue.String("MIT"))
	r.Set("@team/a@1.0.0", a)
	r.Set("@team/a@2.0.0", b)
	Renderer{}.RewriteKeys(r, Options{Color: true})
	if len(r.Keys()) != 1 || r.Keys()[0] != "@team/a" {
		t.Fatal(r.Keys())
	}
	v, _ := r.Get("@team/a")
	l, _ := v.Get("licenses")
	if l.Text != "MIT" {
		t.Fatal(l)
	}
	r = records.NewSet()
	r.Set("foo@1", a)
	Renderer{}.RewriteKeys(r, Options{Color: true, Out: "out"})
	if len(r.Keys()) != 1 {
		t.Fatal(r.Keys())
	}
}

func TestRewriteRealisticCollision(t *testing.T) {
	rows := fixtureRows()
	a, _ := rows.Get("@team/a@1.0.0")
	later := jsvalue.NewObject()
	for _, key := range a.Keys() {
		v, _ := a.Get(key)
		later.Set(key, v)
	}
	later.Set("licenses", jsvalue.String("MIT"))
	ordered := records.NewSet()
	for _, key := range rows.Keys() {
		v, _ := rows.Get(key)
		ordered.Set(key, v)
		if key == "@team/a@1.0.0" {
			ordered.Set("@team/a@2.0.0", later)
		}
	}
	got, err := (Renderer{}).Render(ordered, Options{Color: true}, jsvalue.Undefined())
	want := "└─ @team/a\n   ├─ licenses: MIT\n   ├─ url: https://a.example\n   ├─ name: @team/a\n   ├─ description: n/a\n   ├─ licenseModified: no\n   ├─ licenseText: none\n   └─ copyright: none\n"
	if err != nil || got != want {
		t.Fatalf("got %q error %v", got, err)
	}
	var stdout, stderr bytes.Buffer
	sink := Sink{Stdout: &stdout, Stderr: &stderr}
	if e := sink.Emit(ordered, got, Options{}); e != nil || stdout.String() != want+"\n" || stderr.Len() != 0 {
		t.Fatalf("stdout %q stderr %q error %v", stdout.String(), stderr.String(), e)
	}
}
