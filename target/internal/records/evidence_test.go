package records

import (
	"testing"
	"theseus/license-checker/internal/evidence"
	"theseus/license-checker/internal/jsvalue"
)

type fakeCollector struct{ license jsvalue.Value }

func (f fakeCollector) Collect(in evidence.Input, out *jsvalue.Object) error {
	out.Set("licenses", f.license)
	out.Set("noticeFile", jsvalue.String("NOTICE"))
	return nil
}
func TestProjectEvidence(t *testing.T) {
	m := jsvalue.NewObject()
	m.Set("private", jsvalue.Bool(true))
	m.Set("license", jsvalue.String("MIT"))
	out := jsvalue.NewObject()
	s := jsvalue.NewObject()
	s.Set("noticeFile", jsvalue.Bool(false))
	if e := ProjectEvidence(fakeCollector{jsvalue.String("MIT")}, m, out, Options{Schema: jsvalue.ObjectValue(s)}); e != nil {
		t.Fatal(e)
	}
	v, _ := out.Get("licenses")
	p, _ := out.Get("private")
	notice, _ := out.Get("noticeFile")
	if v.Text != "MIT" || !p.Boolean || notice.Text != "NOTICE" {
		t.Fatal(v, p, notice)
	}
	out = jsvalue.NewObject()
	if e := ProjectEvidence(fakeCollector{jsvalue.Null()}, m, out, Options{}); e != nil {
		t.Fatal(e)
	}
	v, _ = out.Get("licenses")
	if v.Kind != jsvalue.NullKind {
		t.Fatal(v)
	}
}
