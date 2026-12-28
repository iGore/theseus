package termstyle

import "testing"

func TestHasFlag(t *testing.T) {
	if !HasFlag([]string{"node", "app", "---", "--color"}, "color") || HasFlag([]string{"node", "app", "--", "--color"}, "color") {
		t.Fatal("terminator")
	}
}
func TestForceColor(t *testing.T) {
	for _, tc := range []struct {
		argv []string
		env  map[string]string
		want *bool
	}{{[]string{"--no-color", "--color=256"}, nil, ptr(false)}, {[]string{"--color"}, map[string]string{"FORCE_COLOR": "0abc"}, ptr(false)}, {nil, map[string]string{"FORCE_COLOR": "false"}, ptr(true)}, {nil, nil, nil}} {
		got := ForceColor(tc.argv, tc.env)
		if (got == nil) != (tc.want == nil) || got != nil && *got != *tc.want {
			t.Fatalf("got %v", got)
		}
	}
}
func ptr(v bool) *bool { return &v }
