package style

import (
	"testing"
	"theseus.local/licensechecker/model"
)

func TestDetectionPrecedenceAndPlatform(t *testing.T) {
	for _, tt := range []struct {
		env               map[string]string
		args              []string
		tty               bool
		platform, release string
		want              int
	}{
		{map[string]string{"FORCE_COLOR": "yes"}, []string{"node", "tool", "--no-color"}, false, "linux", "", 1},
		{nil, []string{"node", "tool", "--color", "--no-color"}, true, "linux", "", 0},
		{map[string]string{"TERM_PROGRAM": "iTerm.app", "TERM_PROGRAM_VERSION": "3.1"}, nil, true, "darwin", "", 3},
		{map[string]string{"TERM_PROGRAM": "iTerm.app", "TERM_PROGRAM_VERSION": "2.9"}, nil, true, "darwin", "", 2},
		{map[string]string{"TERM_PROGRAM": "Apple_Terminal"}, nil, true, "darwin", "", 2},
		{map[string]string{"TEAMCITY_VERSION": "9.1.4"}, nil, true, "linux", "", 1},
		{map[string]string{"TEAMCITY_VERSION": "9.0.9", "FORCE_COLOR": "1"}, nil, true, "linux", "", 0},
		{map[string]string{"TERM": "dumb"}, nil, true, "linux", "", 0},
		{map[string]string{"COLORTERM": ""}, nil, true, "linux", "", 1},
		{nil, nil, true, "windows", "10.0.14931", 3},
		{nil, nil, true, "windows", "10.0.10586", 2},
		{nil, nil, true, "windows", "6.1.7601", 1},
	} {
		e := model.Environment{Env: tt.env, Argv: tt.args, StdoutTTY: tt.tty}
		got := DetectPlatform(e, tt.platform, tt.release)
		if got.Level != tt.want {
			t.Errorf("%+v => %+v", tt, got)
		}
	}
	s := New(Profile{Enabled: true, Level: 1, Platform: "win32"})
	if got := s.Blue("x"); got != "\x1b[94mx\x1b[39m" {
		t.Fatalf("simple windows %q", got)
	}
	s = New(Profile{Enabled: true, Level: 1, Platform: "win32", Term: "xterm-256color"})
	if got := s.Blue("x"); got != "\x1b[34mx\x1b[39m" {
		t.Fatalf("xterm windows %q", got)
	}
	s = New(Profile{Enabled: false, Level: 3})
	if model.Truthy(s.Support()) != true || s.Blue("x") != "x" {
		t.Fatal("support and enabled collapsed")
	}
	s = New(Profile{Enabled: true, Level: 0})
	if s.Blue("x") != "x" {
		t.Fatal("zero level styled")
	}
}
