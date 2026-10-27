package licensechecker_test

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	lc "theseus.local/licensechecker"
	"theseus.local/licensechecker/model"
)

// Raw installed manifests, not normalized P records or renderer injection.
func TestF003FullProfileProducingRegressions(t *testing.T) {
	for _, tt := range []struct {
		name, body string
		want       []string
	}{
		{"boxed-required-not-created", `{"name":"root","version":"1.0.0","license":"MIT","dependencies":true,"optionalDependencies":{"dep":"1.0.0"}}`, []string{"root@1.0.0"}},
		{"ecma-range", `{"name":"root","version":"1.0.0","license":"MIT","dependencies":{"dep":">=\ufeff1.0.0\u00a0<2"}}`, []string{"dep@1.0.0", "root@1.0.0"}},
		{"malformed-hosted-root", `{"name":"root","version":"1.0.0","repository":"https://github.com/u/p%zz"}`, []string{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			d := t.TempDir()
			child := filepath.Join(d, "node_modules", "dep")
			if err := os.MkdirAll(child, 0700); err != nil {
				t.Fatal(err)
			}
			for p, body := range map[string]string{filepath.Join(d, "package.json"): tt.body, filepath.Join(child, "package.json"): `{"name":"dep","version":"1.0.0","license":"ISC"}`} {
				if err := os.WriteFile(p, []byte(body), 0600); err != nil {
					t.Fatal(err)
				}
			}
			c := lc.New(model.Environment{CWD: d})
			o := model.NewObject()
			o.Set("start", model.String(d))
			o.Set("production", model.Bool(true))
			// A failed root read creates synthetic ANY declarations, so the valid child
			// remains visible. Assert this resolver recovery, not a false terminal scan.
			want := tt.want
			if tt.name == "malformed-hosted-root" {
				want = []string{"dep@1.0.0"}
			}
			result, err := c.Scan(context.Background(), model.ScanOptions{Values: o})
			if err != nil || result.CallbackErr != nil || !reflect.DeepEqual(result.Records.Keys(), want) {
				t.Fatalf("records %v want %v callback=%v terminal=%v", result.Records.Keys(), want, result.CallbackErr, err)
			}
		})
	}
}
