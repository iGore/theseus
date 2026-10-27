package installed

import (
	"testing"
	"theseus.local/licensechecker/internal/npmsemver"
	"theseus.local/licensechecker/internal/orderedjson"
)

// This is an executable warning-production inventory, not a statement-coverage
// threshold. Inputs exercise fixers directly so extras cannot pre-delete an
// invalid script and hide the fixer's own warning branch.
func TestNormalizerWarningProductionCoverage(t *testing.T) {
	bodies := []string{
		`{}`, `{"name":"http","description":true,"repositories":["https://github.com/u/p.git.git"],"modules":true,"scripts":{"tests":"x","invalid":false},"files":[null],"bundleDependencies":["new",false],"dependencies":{"bad":{"nested":true}},"devDependencies":true,"keywords":[false],"bugs":{"web":true,"email":true},"homepage":true,"dependancies":{}}`,
		`{"scripts":true}`, `{"files":true,"bundleDependencies":true,"keywords":true,"dependencies":["a@1"],"bugs":"invalid","homepage":"example.com"}`,
	}
	seen := map[string]bool{}
	n := NewNormalizer(nil, orderedjson.DecodeJSON, npmsemver.New())
	for _, body := range bodies {
		v, err := orderedjson.DecodeJSON([]byte(body))
		if err != nil {
			t.Fatal(err)
		}
		err = n.fix(v.Object(), func(key string, _ ...any) { seen[key] = true })
		if err != nil && body != `{"scripts":true}` {
			t.Fatal(err)
		}
	}
	for _, row := range warningMessages {
		if !seen[row[0]] {
			t.Errorf("warning production lacks executed case: %s", row[0])
		}
	}
	if len(seen) != len(warningMessages) {
		t.Fatalf("warning keys %d want %d", len(seen), len(warningMessages))
	}
}
