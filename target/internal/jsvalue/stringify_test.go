package jsvalue

import "testing"

func TestStringifyReport(t *testing.T) {
	o := NewObject()
	o.Set("b", Undefined())
	o.Set("a", Array([]Value{Undefined(), Null()}))
	got, e := Stringify(ObjectValue(o))
	if e != nil || got != "{\n  \"a\": [\n    null,\n    null\n  ]\n}" {
		t.Fatalf("%q %v", got, e)
	}
	x := NewObject()
	x.Set("10", Number(10))
	x.Set("2", Number(2))
	got, _ = Stringify(ObjectValue(x))
	if got != "{\n  \"2\": 2,\n  \"10\": 10\n}" {
		t.Fatal(got)
	}
}
