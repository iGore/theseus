package jsvalue

import "testing"

func TestIndexOf(t *testing.T) {
	for _, c := range []struct {
		v, n Value
		want int
	}{{String("Custom: X"), String("Custom:"), 0}, {Array([]Value{String("UNKNOWN"), String("MIT")}), String("UNKNOWN"), 0}, {Array([]Value{String("UNKNOWN*"), String("MIT")}), String("UNKNOWN"), -1}, {String("😀x"), String("x"), 2}} {
		got, e := IndexOf(c.v, c.n)
		if e != nil || got != c.want {
			t.Fatal(got, e)
		}
	}
	_, e := IndexOf(Number(7), String("UNKNOWN"))
	if e == nil || e.Error() != "TypeError: moduleInfo.licenses.indexOf is not a function" {
		t.Fatal(e)
	}
}

func TestSelectionIndexOf(t *testing.T) {
	for _, x := range []struct {
		v    Value
		want int
	}{{String("MIT*"), 3}, {Array([]Value{String("MIT*"), String("ISC")}), -1}, {Array([]Value{String("*"), String("ISC")}), 0}} {
		got, err := IndexOfSelection(x.v, String("*"))
		if err != nil || got != x.want {
			t.Fatalf("got %d %v", got, err)
		}
	}
	_, err := IndexOfSelection(Number(7), String("*"))
	if err == nil || err.Error() != "TypeError: license.indexOf is not a function" {
		t.Fatal(err)
	}
}
