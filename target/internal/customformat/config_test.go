package customformat

import (
	"errors"
	"math"
	"reflect"
	"testing"

	"theseus.local/licensechecker/model"
)

type readerFunc func(string) ([]byte, error)

func (f readerFunc) ReadFile(p string) ([]byte, error) { return f(p) }
func decode(t *testing.T, s string) model.Value {
	t.Helper()
	v, e := DecodeJSON([]byte(s))
	if e != nil {
		t.Fatal(e)
	}
	return v
}

func TestLoadAnyJSONAndErrorValues(t *testing.T) {
	for _, s := range []string{"null", "false", "0", `"abc"`, "[]", "{}", `{"nested":[1,null]}`} {
		t.Run(s, func(t *testing.T) {
			l := New(readerFunc(func(p string) ([]byte, error) {
				if p != "relative" {
					t.Fatal(p)
				}
				return []byte(s), nil
			}))
			v := l.Load(model.String("relative"))
			if v.Kind() != decode(t, s).Kind() {
				t.Fatal(v.Kind())
			}
		})
	}
	l := New(readerFunc(func(p string) ([]byte, error) { return nil, errors.New("read failed") }))
	for _, v := range []model.Value{model.Undefined(), model.Null(), model.Bool(false), model.Number(1), model.ArrayValue(model.NewArray()), model.ObjectValue(model.NewObject()), model.ErrorValue("x"), model.FunctionValue(model.NewFunction("f", "f"))} {
		got := l.Load(v)
		if got.Kind() != model.ErrorKind || got.Error().Message != "did not specify a path" {
			t.Fatal(got)
		}
	}
	for _, r := range []readerFunc{func(p string) ([]byte, error) {
		if p != "" {
			t.Fatal(p)
		}
		return nil, errors.New("read failed")
	}, func(string) ([]byte, error) { return []byte("{"), nil }, func(string) ([]byte, error) { return []byte("\xef\xbb\xbf{}"), nil }} {
		v := New(r).Load(model.String(""))
		keys, e := model.OwnKeys(v)
		if e != nil || len(keys) != 0 || !model.Truthy(v) || v.Kind() != model.ErrorKind {
			t.Fatalf("error channel %v %v", v, e)
		}
	}
}

func TestReplacementDoesNotValidate(t *testing.T) {
	for _, s := range []string{"null", "false", "0", "{}", "{"} {
		o := model.NewObject()
		o.Set("customPath", model.String("file"))
		o.Set("customFormat", decode(t, `{"x":"direct"}`))
		got := New(readerFunc(func(string) ([]byte, error) { return []byte(s), nil })).Replace(o)
		if !model.StrictEqual(got, o.Get("customFormat")) {
			t.Fatal("not mutated")
		}
		if s == "{" && got.Kind() != model.ErrorKind {
			t.Fatal("parse failure not value")
		}
	}
	for _, path := range []model.Value{model.Undefined(), model.Null(), model.Bool(false), model.Number(0), model.String("")} {
		o := model.NewObject()
		o.Set("customPath", path)
		v := decode(t, `{"x":1}`)
		o.Set("customFormat", v)
		got := New(readerFunc(func(string) ([]byte, error) { t.Fatal("unexpected read"); return nil, nil })).Replace(o)
		if !model.StrictEqual(got, v) {
			t.Fatal("changed direct format")
		}
	}
}

func TestIncludeStrictFalseAndTiming(t *testing.T) {
	p := Projector{}
	for _, v := range []model.Value{model.Undefined(), model.Bool(false), model.Number(0), model.String(""), decode(t, "{}"), decode(t, "[]"), model.ErrorValue("bad"), model.FunctionValue(model.NewFunction("f", "f"))} {
		ok, e := p.Include(v, "x")
		if e != nil || !ok {
			t.Fatalf("%v %v", ok, e)
		}
	}
	if _, e := p.Include(model.Null(), "repository"); e == nil {
		t.Fatal("null must fail at property access")
	} else {
		var f *model.Fault
		if !errors.As(e, &f) || f.Kind != "Type" {
			t.Fatal(e)
		}
	}
	if e := p.Project(model.Null(), model.NewObject(), model.NewObject()); e != nil {
		t.Fatal("null projection skips before property access")
	}
	for _, s := range []string{`{"x":false}`, `{"x":0}`, `{"x":null}`, `{"x":""}`} {
		ok, e := p.Include(decode(t, s), "x")
		if e != nil || ok == (s == `{"x":false}`) {
			t.Fatal(s, ok, e)
		}
	}
	proto := model.NewObject()
	proto.Set("x", model.Bool(false))
	o := model.NewObject()
	o.OrdinarySet("__proto__", model.ObjectValue(proto))
	if ok, e := p.Include(model.ObjectValue(o), "x"); e != nil || ok {
		t.Fatal("inherited false")
	}
}

func TestProjectionTypesIdentityAndOrder(t *testing.T) {
	p := Projector{}
	format := decode(t, `{"10":"ten","2":"two","name":"","missing":7,"arr":[1],"nil":null,"licenses":false,"repository":false}`)
	node := model.NewObject()
	node.Set("name", model.String("pkg"))
	record := model.NewObject()
	record.Set("licenses", model.String("MIT"))
	if e := p.Project(format, node, record); e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(record.Keys(), []string{"2", "10", "licenses", "name", "missing", "arr", "nil"}) {
		t.Fatal(record.Keys())
	}
	if record.Get("missing").Kind() != model.NumberKind || record.Get("nil").Kind() != model.NullKind || record.Get("name").String() != "pkg" || record.Get("licenses").String() != "MIT" {
		t.Fatal("typed projection")
	}
	if !model.StrictEqual(record.Get("arr"), format.Object().Get("arr")) {
		t.Fatal("cloned reference")
	}
	for _, v := range []model.Value{model.Undefined(), model.Null(), model.Bool(false), model.Number(0), model.Number(math.NaN()), model.String("")} {
		node.Set("x", v)
		f := decode(t, `{"x":{"nested":true}}`)
		r := model.NewObject()
		if e := p.Project(f, node, r); e != nil {
			t.Fatal(e)
		}
		if !model.StrictEqual(r.Get("x"), f.Object().Get("x")) {
			t.Fatal("falsy default")
		}
	}
	for _, v := range []model.Value{decode(t, "{}"), decode(t, "[]"), model.Bool(true), model.Number(3)} {
		node.Set("x", v)
		r := model.NewObject()
		f := decode(t, `{"x":"fallback"}`)
		if e := p.Project(f, node, r); e != nil {
			t.Fatal(e)
		}
		if _, ok := r.Lookup("x"); ok {
			t.Fatal("truthy nonstring inserted")
		}
		r.Set("x", model.Undefined())
		if e := p.Project(f, node, r); e != nil {
			t.Fatal(e)
		}
		if _, ok := r.Lookup("x"); !ok || r.Get("x").Kind() != model.UndefinedKind {
			t.Fatal("present undefined lost")
		}
	}
}

func TestBoxedProjectionAndOrdinaryAssignment(t *testing.T) {
	p := Projector{}
	for _, f := range []model.Value{decode(t, `[1,null]`), model.StringValue(model.JSStringFromUnits([]uint16{0xd800, 'x'}))} {
		r := model.NewObject()
		if e := p.Project(f, model.NewObject(), r); e != nil {
			t.Fatal(e)
		}
		if !reflect.DeepEqual(r.Keys(), []string{"0", "1"}) {
			t.Fatal(r.Keys())
		}
		v, _ := model.Property(f, "0")
		if !model.StrictEqual(r.Get("0"), v) {
			t.Fatal("boxed default")
		}
	}
	f := model.NewFunction("f", "source")
	f.Properties.Set("x", model.Number(8))
	r := model.NewObject()
	if e := p.Project(model.FunctionValue(f), model.NewObject(), r); e != nil || r.Get("x").Number() != 8 {
		t.Fatal(e)
	}
	format := decode(t, `{"__proto__":{"x":9},"y":1}`)
	node := model.NewObject()
	node.OrdinarySet("__proto__", model.Null())
	r = model.NewObject()
	if e := p.Project(format, node, r); e != nil {
		t.Fatal(e)
	}
	if _, ok := r.Lookup("__proto__"); ok || r.OrdinaryGet("x").Number() != 9 {
		t.Fatal("projection bypassed ordinary setter")
	}
}
