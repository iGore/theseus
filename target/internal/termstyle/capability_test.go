package termstyle

import (
	"testing"
	"theseus/license-checker/internal/jsvalue"
)

func TestLevel(t *testing.T) {
	for _, tc := range []struct {
		argv []string
		env  map[string]string
		tty  bool
		want int
	}{{nil, map[string]string{"TERM": "xterm-256color"}, false, 0}, {nil, map[string]string{"TERM": "xterm-256color"}, true, 2}, {[]string{"--color=256"}, nil, false, 2}, {nil, map[string]string{"CI": "", "CIRCLECI": ""}, true, 1}, {[]string{"--color"}, map[string]string{"TEAMCITY_VERSION": "8.0"}, true, 0}} {
		if got := Level(tc.argv, tc.env, tc.tty); got != tc.want {
			t.Errorf("got %d want %d", got, tc.want)
		}
	}
}
func TestCapability(t *testing.T) {
	v := Capability(0)
	if v.Kind != jsvalue.BooleanKind || v.Boolean {
		t.Fatal(v)
	}
	v = Capability(2)
	keys := v.Object.Keys()
	want := []string{"level", "hasBasic", "has256", "has16m"}
	for i, k := range want {
		if keys[i] != k {
			t.Fatal(keys)
		}
	}
	for _, tc := range []struct {
		k string
		b bool
	}{{"hasBasic", true}, {"has256", true}, {"has16m", false}} {
		x, _ := v.Object.Get(tc.k)
		if x.Boolean != tc.b {
			t.Fatal(tc.k)
		}
	}
	n, _ := v.Object.Get("level")
	if n.Number != 2 {
		t.Fatal(n)
	}
}
func TestITermVersionPrefix(t *testing.T) {
	if got := Level(nil, map[string]string{"TERM_PROGRAM": "iTerm.app", "TERM_PROGRAM_VERSION": "3beta"}, true); got != 3 {
		t.Fatalf("got %d", got)
	}
}
