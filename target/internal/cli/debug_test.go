package cli

import "testing"

func TestDebugEnabled(t *testing.T) {
	for _, tc := range []struct {
		env  map[string]string
		want bool
	}{{map[string]string{"DEBUG_NOPT": "0"}, true}, {map[string]string{"NOPT_DEBUG": "false"}, true}, {map[string]string{"DEBUG_NOPT": "", "NOPT_DEBUG": ""}, false}} {
		if DebugEnabled(tc.env) != tc.want {
			t.Fatal(tc)
		}
	}
}
