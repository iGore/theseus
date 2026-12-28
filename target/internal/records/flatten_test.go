package records

import (
	"testing"
	"theseus/license-checker/internal/evidence"
	"theseus/license-checker/internal/installed"
	"theseus/license-checker/internal/jsvalue"
)

type licenseCollector struct{}

func (licenseCollector) Collect(i evidence.Input, o *jsvalue.Object) error {
	v, _ := i.Package.Get("license")
	if v.Kind != jsvalue.UndefinedKind {
		o.Set("licenses", v)
	}
	return nil
}
func node(name, license string) *installed.Node {
	n := installed.NewNode()
	n.Manifest.Set("name", jsvalue.String(name))
	n.Manifest.Set("version", jsvalue.String("1.0.0"))
	n.Manifest.Set("license", jsvalue.String(license))
	return n
}
func TestFlatten(t *testing.T) {
	root := node("root", "MIT")
	root.Root = true
	b1 := node("b", "MIT")
	b2 := node("b", "ISC")
	child := node("omitted", "MIT")
	b2.Dependencies = []installed.Edge{{Name: "omitted", Node: child}}
	root.Dependencies = []installed.Edge{{Name: "b1", Node: b1}, {Name: "b2", Node: b2}}
	s := NewSet()
	a := Assembler{Collector: licenseCollector{}}
	if e := a.Flatten(root, s, Options{}); e != nil {
		t.Fatal(e)
	}
	b, _ := s.Get("b@1.0.0")
	l, _ := b.Get("licenses")
	if l.Text != "MIT" {
		t.Fatal(l)
	}
	if _, ok := s.Get("omitted@1.0.0"); ok {
		t.Fatal("duplicate subtree")
	}
	nameless := installed.NewNode()
	nameless.Dependencies = []installed.Edge{{Name: "x", Node: node("x", "MIT")}}
	s = NewSet()
	if e := a.Flatten(nameless, s, Options{}); e != nil {
		t.Fatal(e)
	}
	if len(s.Keys()) != 1 || s.Keys()[0] != "x@1.0.0" {
		t.Fatal(s.Keys())
	}
	if e := a.Flatten(node("n", "MIT"), NewSet(), Options{Schema: jsvalue.Null()}); e == nil || e.Error() != "TypeError: Cannot read properties of null (reading 'repository')" {
		t.Fatal(e)
	}
}
