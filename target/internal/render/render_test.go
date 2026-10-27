package render

import (
	"strings"
	"testing"
	"theseus.local/licensechecker/internal/style"
	"theseus.local/licensechecker/model"
)

func TestEmptyBoundaries(t *testing.T) {
	for _, tt := range []struct{ mode, want string }{{"tree", ""}, {"json", "{}\n"}, {"csv", "\"module name\",\"license\",\"repository\""}, {"markdown", "\n"}, {"summary", ""}} {
		o := RenderOptions{}
		setMode(&o, tt.mode)
		s, e := New(nil).Format(model.NewObject(), o)
		if e != nil || s != tt.want {
			t.Errorf("%s %q %v", tt.mode, s, e)
		}
	}
	o := RenderOptions{JSON: model.String("yes"), CSV: model.Bool(true), Markdown: model.Bool(true), Summary: model.Bool(true)}
	s, e := New(nil).Format(model.NewObject(), o)
	if e != nil || s != "{}\n" {
		t.Fatalf("priority %q %v", s, e)
	}
}
func TestKeyMutation(t *testing.T) {
	for _, tt := range []struct{ key, want string }{{"pkg@1", ""}, {"@scope/name@1", "@scope/name"}, {"name", "name@undefined"}, {"a@", ""}} {
		r := model.NewObject()
		record := model.ObjectValue(model.NewObject())
		r.Set(tt.key, record)
		_, e := New(nil).Format(r, RenderOptions{Color: model.Bool(true)})
		if e != nil {
			t.Fatal(e)
		}
		if tt.want == "" {
			if len(r.Keys()) != 0 {
				t.Fatal(r.Keys())
			}
		} else if len(r.Keys()) != 1 || r.Keys()[0] != tt.want || !model.StrictEqual(r.Get(tt.want), record) {
			t.Fatal(r.Keys())
		}
	}
	r := model.NewObject()
	r.Set("a@1", model.ObjectValue(model.NewObject()))
	s := style.New(style.Profile{Enabled: true, Level: 1})
	_, e := New(s).Format(r, RenderOptions{Color: model.Bool(true)})
	if e != nil {
		t.Fatal(e)
	}
	want := s.Blue("a") + s.Dim("@") + s.Green("1")
	if len(r.Keys()) != 1 || r.Keys()[0] != want {
		t.Fatal(r.Keys())
	}
	for _, mode := range []string{"json", "csv", "markdown"} {
		r = model.NewObject()
		r.Set("a@1", model.ObjectValue(model.NewObject()))
		o := RenderOptions{Color: model.Bool(true)}
		setMode(&o, mode)
		if _, e := New(nil).Format(r, o); e != nil {
			t.Fatal(e)
		}
		if len(r.Keys()) != 1 {
			t.Fatal("suppression", mode)
		}
	}
	r = model.NewObject()
	r.Set("pkg@1", model.ObjectValue(model.NewObject()))
	if _, e = New(nil).Format(r, RenderOptions{Color: model.Bool(true), Summary: model.Bool(true)}); e != nil || len(r.Keys()) != 0 {
		t.Fatal("summary suppressed mutation", e)
	}
}
func TestTreeIdentity(t *testing.T) {
	r := model.NewObject()
	r.Set("apples", model.String("gala"))
	r.Set("oranges", model.String("mandarin"))
	s, e := AsTree(r)
	if e != nil || s != "├─ apples: gala\n└─ oranges: mandarin\n" {
		t.Fatalf("%q %v", s, e)
	}
	r = model.NewObject()
	child := model.NewObject()
	child.Set("", model.Null())
	child.Set("fn", model.FunctionValue(model.NewFunction("fn", "function fn() {}")))
	r.Set("a", model.ObjectValue(child))
	r.Set("b", model.ObjectValue(child))
	child.Set("parent", model.ObjectValue(r))
	s, e = AsTree(r)
	if e != nil || strings.Count(s, "(circular ref.)") != 2 || !strings.Contains(s, "├──┐\n") || !strings.Contains(s, "fn: function fn() {}") {
		t.Fatalf("%q %v", s, e)
	}
}
func TestCustomHelpers(t *testing.T) {
	r := model.NewObject()
	v := model.NewObject()
	v.Set("licenses", model.ArrayValue(model.NewArray(model.String("MIT"), model.String("ISC"))))
	v.Set("nullable", model.Null())
	r.Set("foo", model.ObjectValue(v))
	format := model.NewObject()
	format.Set("name", model.Bool(false))
	s, e := AsCSV(r, model.ObjectValue(format), model.Undefined())
	if e != nil || s != "\"module name\",\"name\"\n\"foo\",\"undefined\"" {
		t.Fatalf("%q %v", s, e)
	}
	s, e = AsMarkdown(r, model.ObjectValue(format))
	if e != nil || s != " - **[foo](undefined)**\n    - name: undefined" {
		t.Fatalf("%q %v", s, e)
	}
	for _, f := range []model.Value{model.String("ab"), model.ArrayValue(model.NewArray(model.Bool(false))), model.Bool(true), model.Number(1), model.ObjectValue(model.NewObject())} {
		if _, e = AsCSV(r, f, model.String("component")); e != nil {
			t.Fatal(e)
		}
		if _, e = AsMarkdown(r, f); e != nil {
			t.Fatal(e)
		}
	}
	format.Set("licenses", model.Bool(true))
	format.Set("nullable", model.Bool(true))
	s, e = AsCSV(r, model.ObjectValue(format), model.Undefined())
	if e != nil || !strings.Contains(s, "\"undefined\",\"MIT,ISC\",\"null\"") {
		t.Fatalf("%q %v", s, e)
	}
}
func TestSummaryOrdinaryObjects(t *testing.T) {
	r := model.NewObject()
	for i, l := range []model.Value{model.String("MIT"), model.String("MIT"), model.String("ISC"), model.ArrayValue(model.NewArray(model.String("MIT"), model.String("ISC"))), model.String("")} {
		o := model.NewObject()
		o.Set("licenses", l)
		r.Set(string(rune('a'+i)), model.ObjectValue(o))
	}
	s, e := AsSummary(r)
	if e != nil || s != "├─ MIT: 2\n├─ ISC: 1\n└─ MIT,ISC: 1\n" {
		t.Fatalf("%q %v", s, e)
	}
	r = model.NewObject()
	for _, key := range []string{"constructor", "toString", "hasOwnProperty", "__proto__", "2", "1"} {
		o := model.NewObject()
		o.Set("licenses", model.String(key))
		r.Set(key, model.ObjectValue(o))
	}
	s, e = AsSummary(r)
	if e != nil || strings.Contains(s, "__proto__") || !strings.Contains(s, "constructor: NaN") || !strings.HasPrefix(s, "├─ 1: 1\n├─ 2: 1\n") {
		t.Fatalf("%q %v", s, e)
	}
}
