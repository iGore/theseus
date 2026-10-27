package scan

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"theseus.local/licensechecker/model"
)

type spy struct {
	names []string
	opts  []model.DeriveOptions
	fail  bool
}

func (s *spy) Derive(_ context.Context, n *model.Node, o model.DeriveOptions) (*model.Object, error) {
	s.names = append(s.names, n.Manifest.Get("name").String())
	s.opts = append(s.opts, o)
	if s.fail {
		return nil, errors.New("derive terminal")
	}
	n.Manifest.Set("readme", model.String("mutated"))
	r := model.NewObject()
	r.Set("licenses", model.String("UNKNOWN"))
	return r, nil
}
func (s *spy) NormalizeRecord(*model.Object, model.Value, model.Value) error { return nil }
func node(name, version string, root, extra bool) *model.Node {
	o := model.NewObject()
	o.Set("name", model.String(name))
	o.Set("version", model.String(version))
	n := model.NewNode(o)
	n.Root = root
	n.Extraneous = extra
	n.Path = "/root"
	n.Sync()
	return n
}
func TestFirstIdentityCycleInvalidPostorder(t *testing.T) {
	r := node("root", "1", true, false)
	a := node("shared", "1", false, false)
	b := node("shared", "1", false, false)
	hidden := node("hidden", "1", false, false)
	invalid := node("bad", "", false, false)
	valid := node("child", "1", false, false)
	r.SetEdge(model.Edge{Name: "a", Node: a})
	r.SetEdge(model.Edge{Name: "b", Node: b})
	r.SetEdge(model.Edge{Name: "invalid", Node: invalid})
	r.SetEdge(model.Edge{Name: "unmet", Unmet: model.String("*")})
	a.SetEdge(model.Edge{Name: "cycle", Node: r})
	b.SetEdge(model.Edge{Name: "hidden", Node: hidden})
	invalid.SetEdge(model.Edge{Name: "child", Node: valid})
	o := model.NewObject()
	o.Set("relativeLicensePath", model.Bool(true))
	s := &spy{}
	out, e := Flatten(context.Background(), r, o, s)
	if e != nil {
		t.Fatal(e)
	}
	if got := out.Keys(); !reflect.DeepEqual(got, []string{"root@1", "shared@1", "child@1"}) {
		t.Fatal(got)
	}
	if !reflect.DeepEqual(s.names, []string{"root", "shared", "bad", "child", ""}) {
		t.Fatal(s.names)
	}
	for _, opts := range s.opts {
		if opts.OriginalArgs != o || opts.BasePath.String() != "/root" {
			t.Fatal("option forwarding")
		}
	}
	if a.Manifest.Get("readme").String() != "mutated" {
		t.Fatal("copied metadata")
	}
}
func TestPruningMatrix(t *testing.T) {
	for _, x := range []struct {
		p, d bool
		want []string
	}{{false, false, []string{"root", "required", "deep", "extra"}}, {true, false, []string{"root", "required"}}, {false, true, []string{"root", "extra"}}, {true, true, []string{"root"}}} {
		r := node("root", "1", true, false)
		a := node("required", "1", false, false)
		a.SetEdge(model.Edge{Name: "deep", Node: node("deep", "1", false, true)})
		r.SetEdge(model.Edge{Name: "required", Node: a})
		r.SetEdge(model.Edge{Name: "extra", Node: node("extra", "1", false, true)})
		o := model.NewObject()
		o.Set("production", model.Bool(x.p))
		o.Set("development", model.Bool(x.d))
		s := &spy{}
		if _, e := Flatten(context.Background(), r, o, s); e != nil {
			t.Fatal(e)
		}
		if !reflect.DeepEqual(s.names, x.want) {
			t.Fatalf("p=%v d=%v %v", x.p, x.d, s.names)
		}
	}
	r := node("root", "1", true, true)
	o := model.NewObject()
	o.Set("production", model.Bool(true))
	s := &spy{}
	_, _ = Flatten(context.Background(), r, o, s)
	if len(s.names) != 0 {
		t.Fatal("production root exemption invented")
	}
}
func TestForwardingAndTerminal(t *testing.T) {
	o := model.NewObject()
	o.Set("start", model.String("./unchanged"))
	o.Set("direct", model.Bool(true))
	r := ResolverOptions(o, nil)
	if r.Start.String() != "./unchanged" || r.Depth.Kind() != model.BoolKind || !r.Dev {
		t.Fatal(r)
	}
	o.Set("production", model.String("truthy"))
	if ResolverOptions(o, nil).Dev {
		t.Fatal("dev")
	}
	s := &spy{fail: true}
	if _, e := Flatten(context.Background(), node("a", "1", true, false), o, s); e == nil {
		t.Fatal("terminal lost")
	}
}

func TestTraversalCoercionIntegerOrderAndOrdinaryIdentity(t *testing.T) {
	r := node("root", "1", true, false)
	r.SetEdge(model.Edge{Name: "10", Node: node("ten", "1", false, false)})
	r.SetEdge(model.Edge{Name: "2", Node: node("two", "1", false, false)})
	a := node("unused", "1", false, false)
	a.Manifest.Set("name", model.ArrayValue(model.NewArray(model.String("x"), model.String("y"))))
	a.Manifest.Set("version", model.Number(2))
	r.SetEdge(model.Edge{Name: "a", Node: a})
	s := &spy{}
	got, err := Flatten(context.Background(), r, model.NewObject(), s)
	if err != nil || !reflect.DeepEqual(got.Keys(), []string{"root@1", "two@1", "ten@1", "x,y@2"}) {
		t.Fatal(got, err)
	}
	// The selected model treats objects as opaque ordinary coercion values;
	// it does not evaluate user-defined methods as JavaScript code.
	bad := model.NewObject()
	bad.Set("toString", model.Null())
	bad.Set("valueOf", model.Null())
	a.Manifest.Set("name", model.ObjectValue(bad))
	got, err = Flatten(context.Background(), a, model.NewObject(), s)
	if err != nil || !reflect.DeepEqual(got.Keys(), []string{"[object Object]@2"}) {
		t.Fatal(got, err)
	}
}
