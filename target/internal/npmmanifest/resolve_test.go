package npmmanifest

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveLocal(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "node_modules", "x")
	if e := os.MkdirAll(p, 0755); e != nil {
		t.Fatal(e)
	}
	for n, s := range map[string]string{"package.json": `{"main":"index.js"}`, "index.js": ""} {
		if e := os.WriteFile(filepath.Join(p, n), []byte(s), 0600); e != nil {
			t.Fatal(e)
		}
	}
	got, e := ResolveLocal("x", dir)
	if e != nil || got != filepath.Join(p, "index.js") {
		t.Fatal(got, e)
	}
	if _, e = ResolveLocal("missing", dir); e == nil {
		t.Fatal("expected error")
	}
}
func TestResolveCore(t *testing.T) {
	got, e := ResolveLocal("fs", t.TempDir())
	if e != nil || got != "fs" {
		t.Fatal(got, e)
	}
}

func TestCoreVersion(t *testing.T) {
	for _, tc := range []struct {
		name, version string
		want          bool
	}{
		{"fs", "0.1.0", true}, {"node:fs", "14.17.0", false},
		{"node:fs", "14.18.0", true}, {"node:fs", "15.0.0", false},
		{"node:fs", "16.0.0", true}, {"_debugger", "8.0.0", false},
	} {
		if got := isCoreAt(tc.name, tc.version); got != tc.want {
			t.Errorf("%s %s: %v", tc.name, tc.version, got)
		}
	}
}
