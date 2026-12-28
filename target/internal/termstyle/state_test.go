package termstyle

import "testing"

func TestNewState(t *testing.T) {
	s := NewState(nil, map[string]string{"TERM": "xterm-256color"}, false, true)
	if s.Stdout.Enabled || s.Stdout.Level != 0 || !s.Stderr.Enabled || s.Stderr.Level != 2 {
		t.Fatal(s)
	}
}
