package diag

import (
	"bytes"
	"testing"

	"theseus/license-checker/internal/jsvalue"
)

func TestFormat(t *testing.T) {
	c := NewConsole(&bytes.Buffer{}, &bytes.Buffer{}, Profile{Depth: -1})
	o := jsvalue.NewObject()
	o.Set("a", jsvalue.NewValue(true))
	if got := c.Format(o, o, []any{1}, 2); got != "[Object] [Object] [Array] 2" {
		t.Fatal(got)
	}
	if got := c.Format("parse", []any{}, jsvalue.NewObject(), []any{}); got != "parse [] {} []" {
		t.Fatal(got)
	}
	for _, tt := range []struct {
		args []any
		want string
	}{
		{[]any{"arg=%j shRes=%j", "--x", nil}, `arg="--x" shRes=null`},
		{[]any{"k=%s val=%j", "x", jsvalue.Undefined}, "k=x val=undefined"},
		{[]any{"invalid: customFormat=bad", jsvalue.NewObject()}, "invalid: customFormat=bad {}"},
	} {
		if got := c.Format(tt.args...); got != tt.want {
			t.Fatalf("%q != %q", got, tt.want)
		}
	}
}

func TestNewConsole(t *testing.T) {
	var a, b, c, d bytes.Buffer
	p1, p2 := Profile{Depth: -1}, Profile{Depth: 2}
	x, y := NewConsole(&a, &b, p1), NewConsole(&c, &d, p2)
	if x.stdout != &a || x.stderr != &b || x.profile != p1 || y.stdout != &c || y.stderr != &d || y.profile != p2 {
		t.Fatal("wrong console dependencies")
	}
	if a.Len()+b.Len()+c.Len()+d.Len() != 0 {
		t.Fatal("constructor wrote output")
	}
}

func TestError(t *testing.T) {
	var out, err bytes.Buffer
	c := NewConsole(&out, &err, Profile{Depth: -1})
	c.Error("parse", []any{}, jsvalue.NewObject(), []any{})
	if out.String() != "" || err.String() != "parse [] {} []\n" {
		t.Fatalf("%q %q", out.String(), err.String())
	}
}
