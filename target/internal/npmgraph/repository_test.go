package npmgraph

import "testing"

func TestNormalizeRepository(t *testing.T) {
	for _, tc := range []struct {
		value any
		want  string
	}{
		{map[string]any{"type": "git", "url": "https://code.example/alpha.git"}, "https://code.example/alpha"},
		{"git+https://github.com/isaacs/abbrev-js.git", "https://github.com/isaacs/abbrev-js"},
	} {
		if got := NormalizeRepository(tc.value); got != tc.want {
			t.Errorf("%v: %q != %q", tc.value, got, tc.want)
		}
	}
}
