package installed

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"theseus/license-checker/internal/diag"
)

func TestResolve(t *testing.T) {
	dir := t.TempDir()
	r := &Resolver{}
	n, e := r.Resolve(filepath.Join(dir, "absent"), Options{})
	if e != nil || n == nil || len(n.Dependencies) != 0 {
		t.Fatal(n, e)
	}
	if e = os.MkdirAll(filepath.Join(dir, "node_modules", "b"), 0755); e != nil {
		t.Fatal(e)
	}
	for p, s := range map[string]string{"package.json": `{"name":"root","version":"1.0.0","dependencies":{"b":"1.x"}}`, "node_modules/b/package.json": `{"name":"b","version":"1.0.0"}`} {
		if e = os.WriteFile(filepath.Join(dir, p), []byte(s), 0600); e != nil {
			t.Fatal(e)
		}
	}
	n, e = r.Resolve(dir, Options{})
	if e != nil || findEdge(n.Dependencies, "b").Node == nil {
		t.Fatal(n, e)
	}
}
func TestResolveSelfCycle(t *testing.T) {
	dir := t.TempDir()
	if e := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"root","version":"1.0.0","dependencies":{"root":"1.x"}}`), 0600); e != nil {
		t.Fatal(e)
	}
	r := &Resolver{}
	n, e := r.Resolve(dir, Options{})
	if e != nil || findEdge(n.Dependencies, "root").Node != n {
		t.Fatal(n, e)
	}
}
func TestResolveDebugEmptyFindUnmet(t *testing.T) {
	dir := t.TempDir()
	if e := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"desk","version":"1.0.0"}`), 0600); e != nil {
		t.Fatal(e)
	}
	var buf bytes.Buffer
	r := Resolver{Logger: diag.NewLoggers(diag.Config{Env: map[string]string{"NODE_DEBUG": "read-installed"}, PID: 123, Stderr: &buf})}
	if _, e := r.Resolve(dir, Options{}); e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(buf.String(), "find unmet parent=null obj= desk") {
		t.Fatal(buf.String())
	}
}
