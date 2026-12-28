package evidence

import "testing"

func TestTransformLicenseText(t *testing.T) {
	for _, c := range []struct {
		s    string
		csv  bool
		want string
	}{{"a\n\"b\"\n", false, "a\n\"b\""}, {"a\n\"b\"\n", true, "a 'b'"}, {"Copyright D\r\nSecond line\r\n\r\nCopyright D\r\nSecond line\r\n\r\nCopyright Other\r\n\r\nApache License \"notice\"\r\n", true, "Copyright D Second line  Copyright D Second line  Copyright Other  Apache License 'notice'"}} {
		if got := TransformLicenseText(c.s, c.csv); got != c.want {
			t.Fatalf("%q != %q", got, c.want)
		}
	}
}
func TestJSTrimWhitespace(t *testing.T) {
	for _, c := range []struct{ s, w string }{{"\ufeff \tMIT\r\n", "MIT"}, {" A \n B ", "A \n B"}, {"\u0085A\u0085", "\u0085A\u0085"}} {
		if got := jsTrim(c.s); got != c.w {
			t.Fatalf("%q != %q", got, c.w)
		}
	}
}
