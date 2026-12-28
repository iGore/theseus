package jsvalue

import "testing"

func TestNewError(t *testing.T) {
	v := NewError("did not specify a path")
	n, _ := v.Object.Get("name")
	m, _ := v.Object.Get("message")
	if !Truthy(v) || v.Kind != ErrorKind || n.Text != "Error" || m.Text != "did not specify a path" || len(v.Object.Keys()) != 0 {
		t.Fatal(v)
	}
}
func TestNewSyntaxError(t *testing.T) {
	v := NewSyntaxError("Unexpected end of JSON input")
	n, _ := v.Object.Get("name")
	m, _ := v.Object.Get("message")
	if !Truthy(v) || v.Kind != ErrorKind || n.Text != "SyntaxError" || m.Text != "Unexpected end of JSON input" || len(v.Object.Keys()) != 0 {
		t.Fatal(v)
	}
}
