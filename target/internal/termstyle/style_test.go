package termstyle

import "testing"

func TestWrap(t *testing.T) {
	off := NewState(nil, nil, false, false)
	on := NewState([]string{"--color"}, nil, false, false)
	for _, tc := range []struct {
		s          State
		text, want string
	}{{off, "x", "x"}, {on, "x", "\x1b[1mx\x1b[22m"}, {on, "a\x1b[22mb", "\x1b[1ma\x1b[1mb\x1b[22m"}, {on, "a\r\nb", "\x1b[1ma\x1b[22m\r\n\x1b[1mb\x1b[22m"}} {
		if got := tc.s.Wrap("bold", tc.text); got != tc.want {
			t.Errorf("%q != %q", got, tc.want)
		}
	}
}

func TestReportColors(t *testing.T) {
	enabled := State{Stdout: Stream{Enabled: true, Level: 1}}
	disabled := State{}
	for _, tc := range []struct {
		s                 State
		style, text, want string
	}{
		{enabled, "blue", "a\nb", "\x1b[34ma\x1b[39m\n\x1b[34mb\x1b[39m"},
		{disabled, "blue", "foo", "foo"}, {enabled, "green", "", ""},
		{enabled, "dim", "a\r\nb", "\x1b[2ma\x1b[22m\r\n\x1b[2mb\x1b[22m"},
		{enabled, "green", "a\x1b[39mb", "\x1b[32ma\x1b[32mb\x1b[39m"},
	} {
		if got := tc.s.Wrap(tc.style, tc.text); got != tc.want {
			t.Errorf("got %q want %q", got, tc.want)
		}
	}
}
