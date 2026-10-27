package style

import (
	"testing"
	"theseus.local/licensechecker/model"
)

func TestApplicationStyles(t *testing.T) {
	s := New(Profile{Enabled: true, Level: 1})
	for _, tt := range []struct{ got, want string }{
		{s.Blue("a") + s.Dim("@") + s.Green("1"), "\x1b[34ma\x1b[39m\x1b[2m@\x1b[22m\x1b[32m1\x1b[39m"},
		{s.BoldRed("UNKNOWN"), "\x1b[1m\x1b[31mUNKNOWN\x1b[39m\x1b[22m"},
		{s.Blue(""), ""},
		{s.Apply([]string{"blue", "green"}, "x"), "\x1b[34m\x1b[32mx\x1b[34m\x1b[39m"},
		{s.Blue("a\nb"), "\x1b[34ma\x1b[39m\n\x1b[34mb\x1b[39m"},
		{s.Blue("a\r\nb"), "\x1b[34ma\x1b[39m\r\n\x1b[34mb\x1b[39m"},
		{s.Blue("a\x1b[39mb"), "\x1b[34ma\x1b[34mb\x1b[39m"},
		{s.Apply([]string{"blue"}), ""},
		{s.Apply([]string{"blue"}, "a", "b"), "\x1b[34ma b\x1b[39m"},
		{New(Profile{}).BoldRed("UNLICENSED"), "UNLICENSED"},
	} {
		if tt.got != tt.want {
			t.Errorf("got %q want %q", tt.got, tt.want)
		}
	}
}
func TestDetection(t *testing.T) {
	for _, tt := range []struct {
		env   map[string]string
		args  []string
		tty   bool
		level int
	}{
		{nil, nil, false, 0}, {map[string]string{"TERM": "xterm"}, nil, true, 1}, {map[string]string{"TERM": "xterm-256color"}, nil, true, 2},
		{map[string]string{"FORCE_COLOR": "1"}, nil, false, 1}, {map[string]string{"FORCE_COLOR": "0"}, []string{"node", "tool", "--color=16m"}, true, 0},
		{nil, []string{"node", "tool", "--color=256"}, false, 2}, {map[string]string{"COLORTERM": "truecolor"}, nil, true, 3},
		{map[string]string{"CI": "1"}, nil, true, 0}, {map[string]string{"CI": "1", "GITLAB_CI": "1"}, nil, true, 1},
		{nil, []string{"node", "tool", "--", "--color"}, false, 0},
	} {
		p := Detect(model.Environment{Env: tt.env, Argv: tt.args, StdoutTTY: tt.tty})
		if p.Level != tt.level || p.Enabled != (tt.level > 0) {
			t.Errorf("%+v -> %+v", tt, p)
		}
		v := New(p).Support()
		if (v.Kind() == model.BoolKind) != (tt.level == 0) {
			t.Fatal("support type")
		}
	}
}
