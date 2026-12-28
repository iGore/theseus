package report

import (
	"testing"
	"theseus/license-checker/internal/jsvalue"
)

func TestTree(t *testing.T) {
	o := jsvalue.NewObject()
	o.Set("foo", jsvalue.Array([]jsvalue.Value{jsvalue.Number(1), jsvalue.Number(2)}))
	o.Set("bar", jsvalue.Null())
	s, e := AsTree(jsvalue.ObjectValue(o))
	if e != nil || s != "├─ foo\n│  ├─ 0: 1\n│  └─ 1: 2\n└─ bar\n" {
		t.Fatalf("%q %v", s, e)
	}
	o.Set("hasOwnProperty", jsvalue.String("x"))
	_, e = AsTree(jsvalue.ObjectValue(o))
	if e == nil || e.Error() != "TypeError: obj.hasOwnProperty is not a function" {
		t.Fatal(e)
	}
}
func TestTreeCircularAndEmpty(t *testing.T) {
	o := jsvalue.NewObject()
	o.Set("", jsvalue.String("x"))
	o.Set("self", jsvalue.ObjectValue(o))
	s, e := AsTree(jsvalue.ObjectValue(o))
	if e != nil || s != "├──┐: x\n└─ self (circular ref.)\n" {
		t.Fatalf("%q %v", s, e)
	}
	s, e = AsTree(jsvalue.Array([]jsvalue.Value{jsvalue.ObjectValue(jsvalue.NewObject())}))
	if e != nil || s != "└─ 0\n" {
		t.Fatalf("%q %v", s, e)
	}
}
