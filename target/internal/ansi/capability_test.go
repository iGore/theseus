package ansi

import "testing"

func TestNew(t *testing.T) {
	off := New(Inputs{})
	if off.SupportsColor != nil || off.Enabled || off.Level != 0 {
		t.Fatal(off)
	}
	on := New(Inputs{Env: map[string]string{"FORCE_COLOR": "1"}})
	if on.SupportsColor == nil || on.SupportsColor.Level != 1 || !on.SupportsColor.HasBasic || on.SupportsColor.Has256 || !on.Enabled {
		t.Fatal(on)
	}
	on.Enabled = false
	if on.SupportsColor.Level != 1 {
		t.Fatal("styling switch changed detected capability")
	}
}

func TestDetectLevel(t *testing.T) {
	tests := []struct {
		name string
		in   Inputs
		want int
	}{
		{"not tty", Inputs{}, 0},
		{"force overrides flag", Inputs{Args: []string{"--color"}, Env: map[string]string{"FORCE_COLOR": "0"}}, 0},
		{"forced no tty", Inputs{Env: map[string]string{"FORCE_COLOR": "1"}}, 1},
		{"256 no tty", Inputs{Args: []string{"--color=256"}}, 2},
		{"16m", Inputs{Args: []string{"--color=16m"}}, 3},
		{"disable before 16m", Inputs{Args: []string{"--no-color", "--color=16m"}}, 0},
		{"known ci", Inputs{TTY: true, Env: map[string]string{"CI": "", "TRAVIS": ""}}, 1},
		{"unknown ci", Inputs{TTY: true, Env: map[string]string{"CI": "", "TERM": "xterm"}}, 0},
		{"teamcity", Inputs{TTY: true, Env: map[string]string{"TEAMCITY_VERSION": "9.01.2"}}, 1},
		{"teamcity old", Inputs{TTY: true, Env: map[string]string{"TEAMCITY_VERSION": "9.0.2"}}, 0},
		{"truecolor", Inputs{TTY: true, Env: map[string]string{"COLORTERM": "truecolor"}}, 3},
		{"iterm old", Inputs{TTY: true, Env: map[string]string{"TERM_PROGRAM": "iTerm.app", "TERM_PROGRAM_VERSION": "2.9"}}, 2},
		{"iterm new", Inputs{TTY: true, Env: map[string]string{"TERM_PROGRAM": "iTerm.app", "TERM_PROGRAM_VERSION": "3.1"}}, 3},
		{"apple terminal", Inputs{TTY: true, Env: map[string]string{"TERM_PROGRAM": "Apple_Terminal"}}, 2},
		{"term 256", Inputs{TTY: true, Env: map[string]string{"TERM": "xterm-256color"}}, 2},
		{"term basic", Inputs{TTY: true, Env: map[string]string{"TERM": "xterm"}}, 1},
		{"colorterm exists", Inputs{TTY: true, Env: map[string]string{"COLORTERM": ""}}, 1},
		{"force nan", Inputs{Env: map[string]string{"FORCE_COLOR": "false"}}, 1},
		{"force zero prefix", Inputs{TTY: true, Env: map[string]string{"FORCE_COLOR": "0xyz", "TERM": "xterm"}}, 0},
		{"after terminator", Inputs{Args: []string{"--", "--color=256"}}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DetectLevel(tt.in); got != tt.want {
				t.Fatalf("got %d want %d", got, tt.want)
			}
		})
	}
}

func TestHasFlag(t *testing.T) {
	for _, tc := range []struct {
		flag string
		argv []string
		want bool
	}{
		{"color", []string{"--color"}, true}, {"color", []string{"--", "--color"}, false},
		{"v", []string{"-v"}, true}, {"--color", []string{"--color", "--"}, true},
	} {
		if got := HasFlag(tc.flag, tc.argv); got != tc.want {
			t.Fatalf("%v: %v", tc.argv, got)
		}
	}
}
