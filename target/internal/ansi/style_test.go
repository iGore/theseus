package ansi

import "testing"

func TestStyle(t *testing.T) {
	c := New(Inputs{Env: map[string]string{"FORCE_COLOR": "1"}})
	for _, tt := range []struct {
		text   string
		styles []Style
		want   string
	}{
		{"UNKNOWN", []Style{Bold, Red}, "\x1b[1m\x1b[31mUNKNOWN\x1b[39m\x1b[22m"},
		{"a\x1b[39mb\x1b[39mc", []Style{Blue}, "\x1b[34ma\x1b[34mb\x1b[34mc\x1b[39m"},
		{"a\nb\r\nc", []Style{Blue}, "\x1b[34ma\x1b[39m\n\x1b[34mb\x1b[39m\r\n\x1b[34mc\x1b[39m"},
		{"", []Style{Red}, ""},
	} {
		if got := c.Style(tt.text, tt.styles...); got != tt.want {
			t.Fatalf("%q != %q", got, tt.want)
		}
	}
	c.Enabled = false
	if c.Style("hello", Red) != "hello" {
		t.Fatal("disabled")
	}
}
