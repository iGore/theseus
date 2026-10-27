package args

import (
	"math"
	"reflect"
	"testing"
	"theseus.local/licensechecker/model"
)

func TestDefaultsAllBranches(t *testing.T) {
	support := model.ObjectValue(model.NewObject())
	p := New(Context{CWD: "/work", ColorSupport: support, Argv: []string{"n", "t", "--direct"}})
	empty := model.NewObject()
	r, e := p.Defaults(empty)
	if e != nil {
		t.Fatal(e)
	}
	if r.Values != empty || !reflect.DeepEqual(empty.Keys(), []string{"color", "start", "relativeLicensePath", "direct"}) || !model.StrictEqual(empty.Get("color"), support) || !math.IsInf(empty.Get("direct").Number(), 1) {
		t.Fatal("empty defaults")
	}
	falsy := []model.Value{model.Undefined(), model.Null(), model.Bool(false), model.Number(0), model.Number(math.NaN()), model.String("")}
	truthy := []model.Value{model.Bool(true), model.String("false"), model.Number(2), model.ArrayValue(model.NewArray()), support, model.FunctionValue(model.NewFunction("f", "f")), model.ErrorValue("bad")}
	for _, v := range append(falsy, truthy...) {
		o := model.NewObject()
		o.Set("direct", v)
		o.Set("start", v)
		o.Set("relativeLicensePath", v)
		o.Set("extra", v)
		got, e := p.Defaults(o)
		if e != nil {
			t.Fatal(e)
		}
		extra, present := o.Lookup("extra")
		// StrictEqual deliberately implements JS ===: NaN !== NaN. Check
		// preservation of that numeric payload separately, not by changing ===.
		preserved := model.StrictEqual(extra, v)
		if v.Kind() == model.NumberKind && math.IsNaN(v.Number()) {
			preserved = extra.Kind() == model.NumberKind && math.IsNaN(extra.Number())
		}
		if got.Values != o || !present || !preserved {
			t.Fatal("mutation")
		}
		yes := model.Truthy(v)
		if o.Get("relativeLicensePath").Bool() != yes {
			t.Fatal("truthiness")
		}
		if yes {
			if o.Get("direct").Number() != 0 || !model.StrictEqual(o.Get("start"), v) {
				t.Fatal("truthy branch")
			}
		} else if !math.IsInf(o.Get("direct").Number(), 1) || o.Get("start").String() != "/work" {
			t.Fatal("falsy branch")
		}
	}
	for _, mode := range []string{"json", "csv", "markdown", "summary"} {
		o := model.NewObject()
		o.Set(mode, model.String("yes"))
		o.Set("color", model.Bool(true))
		_, e := p.Defaults(o)
		if e != nil {
			t.Fatal(e)
		}
		if o.Get("color").Bool() != (mode == "summary") {
			t.Fatal(mode)
		}
	}
	for _, v := range []model.Value{model.Null(), model.Bool(false), model.Bool(true)} {
		o := model.NewObject()
		o.Set("color", v)
		_, e := p.Defaults(o)
		if e != nil || !model.StrictEqual(o.Get("color"), v) {
			t.Fatal("explicit color", e)
		}
	}
	o := model.NewObject()
	o.Set("direct", model.Bool(true))
	_, _ = p.Defaults(o)
	if o.Get("direct").Number() != 0 {
		t.Fatal("first direct")
	}
	_, _ = p.Defaults(o)
	if !math.IsInf(o.Get("direct").Number(), 1) {
		t.Fatal("second direct")
	}
	omitted, e := p.Defaults(nil)
	if e != nil || omitted.Values.Get("direct").Number() != 0 {
		t.Fatal("omitted", e)
	}
	if _, ok := omitted.Values.Lookup("argv"); ok {
		t.Fatal("omitted unclean")
	}
}

func TestUndefinedColorUsesExactSupport(t *testing.T) {
	for _, support := range []model.Value{model.Bool(false), model.Bool(true), model.ObjectValue(model.NewObject())} {
		p := New(Context{CWD: "/work", ColorSupport: support})
		for _, present := range []bool{false, true} {
			o := model.NewObject()
			if present {
				o.Set("color", model.Undefined())
			}
			got, err := p.Defaults(o)
			color, own := o.Lookup("color")
			if err != nil || got.Values != o || !own || !model.StrictEqual(color, support) {
				t.Fatalf("exact support fallback, present=%v: %v", present, err)
			}
		}
	}
}
