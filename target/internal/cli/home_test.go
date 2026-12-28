package cli

import "testing"

func TestHomeMemo(t *testing.T) {
	v := "/home/a"
	h := NewHome(func() string { return v })
	if h.Get() != v {
		t.Fatal("first")
	}
	v = "/home/b"
	if h.Get() != "/home/a" {
		t.Fatal("not memoized")
	}
}
func TestResolvePath(t *testing.T) {
	for _, tc := range []struct{ v, want string }{{"./report", "/audit/desk/report"}, {"~/x", "/home/a/x"}, {"false", "/audit/desk/false"}, {"/abs", "/abs"}} {
		if got := ResolvePath(tc.v, "/audit/desk", "/home/a"); got != tc.want {
			t.Fatal(got, tc.want)
		}
	}
}
