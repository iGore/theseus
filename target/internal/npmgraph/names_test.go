package npmgraph

import (
	"testing"

	"theseus/license-checker/internal/jsvalue"
)

func TestValidateName(t *testing.T) {
	for _, tc := range []struct {
		name string
		want string
	}{
		{"@scope/name", ""},
		{".bad", `Invalid name: ".bad"`},
		{"node_modules", `Invalid name: "node_modules"`},
		{"a/b", `Invalid name: "a/b"`},
		{"valid-name", ""},
	} {
		err := validateName(jsvalue.NewValue(tc.name))
		if tc.want == "" && err != nil || tc.want != "" && (err == nil || err.Error() != tc.want) {
			t.Errorf("%q: %v", tc.name, err)
		}
	}
}
