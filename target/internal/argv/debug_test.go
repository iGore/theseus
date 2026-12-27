package argv

import "testing"

func TestParserDebugEnabled(t *testing.T) {
	for _, tt := range []struct {
		env  map[string]string
		want bool
	}{
		{nil, false}, {map[string]string{"DEBUG_NOPT": "0"}, true},
		{map[string]string{"NOPT_DEBUG": "false"}, true}, {map[string]string{"DEBUG_NOPT": ""}, false},
	} {
		if got := ParserDebugEnabled(tt.env); got != tt.want {
			t.Fatalf("%v => %v", tt.env, got)
		}
	}
}
