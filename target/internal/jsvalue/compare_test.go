package jsvalue

import "testing"

func TestCompareUTF16(t *testing.T) {
	for _, x := range []struct {
		a, b string
		want int
	}{{"a", "b", -1}, {"a", "a", 0}, {"😀", "\uE000", -1}} {
		if got := CompareUTF16(x.a, x.b); got != x.want {
			t.Fatalf("%q %q: %d", x.a, x.b, got)
		}
	}
}
