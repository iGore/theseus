package installed

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"theseus/license-checker/internal/diag"
)

func TestLoadNode(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "linked")
	if e := os.Mkdir(target, 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(target, "package.json"), []byte(`{"name":"x","version":"1.0.0"}`), 0600); e != nil {
		t.Fatal(e)
	}
	a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	if e := os.Symlink(target, a); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(target, b); e != nil {
		t.Fatal(e)
	}
	r := &Resolver{}
	n, e := r.LoadNode(a, nil, 0)
	if e != nil {
		t.Fatal(e)
	}
	m, e := r.LoadNode(b, nil, 0)
	if e != nil || m != n || m.Path != a {
		t.Fatal(n, m, e)
	}
	n, e = r.LoadNode(filepath.Join(dir, "missing"), nil, 0)
	if e != nil || n == nil || len(n.Dependencies) != 0 {
		t.Fatal(n, e)
	}
}
func TestLoadChildren(t *testing.T) {
	dir := t.TempDir()
	write := func(p, s string) {
		p = filepath.Join(dir, p)
		if e := os.MkdirAll(filepath.Dir(p), 0755); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(p, []byte(s), 0600); e != nil {
			t.Fatal(e)
		}
	}
	write("package.json", `{"name":"root","version":"1.0.0","dependencies":{"b":"1.x"}}`)
	write("node_modules/b/package.json", `{"name":"b","version":"1.0.0","dependencies":{"j":"1.x"}}`)
	write("node_modules/b/node_modules/j/package.json", `{"name":"j","version":"1.0.0"}`)
	zero := 0.0
	r := &Resolver{Options: CloneOptions(Options{Depth: &zero})}
	n, e := r.LoadNode(dir, nil, 0)
	if e != nil {
		t.Fatal(e)
	}
	if e = r.LoadChildren(n); e != nil {
		t.Fatal(e)
	}
	b := findEdge(n.Dependencies, "b")
	if b.Node == nil || findEdge(b.Node.Dependencies, "j").Node != nil {
		t.Fatal(b)
	}
	if e = os.WriteFile(filepath.Join(dir, "node_modules", "@bad"), nil, 0600); e != nil {
		t.Fatal(e)
	}
	r = &Resolver{Options: CloneOptions(Options{})}
	n, _ = r.LoadNode(dir, nil, 0)
	if e = r.LoadChildren(n); e != nil {
		t.Fatal(e)
	}
	if findEdge(n.Dependencies, "b").Node != nil {
		t.Fatal("bad scope not discarded")
	}
}
func TestLoadNodeResolverDebug(t *testing.T) {
	dir := t.TempDir()
	real, e := filepath.EvalSymlinks(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"desk","version":"1.0.0"}`), 0600); e != nil {
		t.Fatal(e)
	}
	for _, enabled := range []bool{false, true} {
		var output bytes.Buffer
		env := map[string]string{}
		if enabled {
			env["NODE_DEBUG"] = "read-installed"
		}
		r := Resolver{Logger: diag.NewLoggers(diag.Config{Env: env, Stderr: &output, PID: 123})}
		n, e := r.LoadNode(dir, nil, 0)
		if e != nil || n == nil || n.RealPath != real {
			t.Fatal(n, e)
		}
		want := fmt.Sprintf("READ-INSTALLED 123: realpath(%q) = %q\n", dir, real)
		if enabled && !strings.Contains(output.String(), want) || !enabled && output.Len() != 0 {
			t.Fatal(output.String())
		}
	}
}
func TestLoadChildrenDebugNext(t *testing.T) {
	dir := t.TempDir()
	real, e := filepath.EvalSymlinks(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"desk","version":"1.0.0"}`), 0600); e != nil {
		t.Fatal(e)
	}
	for _, enabled := range []bool{false, true} {
		var buf bytes.Buffer
		env := map[string]string{}
		if enabled {
			env["NODE_DEBUG"] = "read-installed"
		}
		r := Resolver{Logger: diag.NewLoggers(diag.Config{Env: env, Stderr: &buf, PID: 123})}
		n, e := r.LoadNode(dir, nil, 0)
		if e != nil {
			t.Fatal(e)
		}
		buf.Reset()
		if e = r.LoadChildren(n); e != nil {
			t.Fatal(e)
		}
		want := "READ-INSTALLED 123: next [] object null " + real + "\n"
		if enabled && !strings.Contains(buf.String(), want) || !enabled && buf.Len() != 0 {
			t.Fatal(buf.String())
		}
		if len(n.Dependencies) != 0 {
			t.Fatal(n.Dependencies)
		}
	}
}
