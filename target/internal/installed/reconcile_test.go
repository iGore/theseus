package installed

import (
	"bytes"
	"strings"
	"testing"
	"theseus/license-checker/internal/diag"
	"theseus/license-checker/internal/jsvalue"
)

func TestResolveDependency(t *testing.T) {
	root := NewNode()
	b := NewNode()
	b.Parent = root
	b.RealName = "b"
	b.Path = "/audit/desk/node_modules/b"
	b.Manifest.Set("version", jsvalue.String("1.0.0"))
	b.Dependencies = []Edge{{Name: "b", Range: jsvalue.String("1.x")}}
	root.Dependencies = []Edge{{Name: "b", Node: b}}
	r := &Resolver{}
	if e := r.ResolveDependency(b, "b"); e.Node != b {
		t.Fatal(e)
	}
	a := NewNode()
	a.Parent = root
	a.Path = "/audit/desk/node_modules/@team/a"
	a.Dependencies = []Edge{{Name: "b", Range: jsvalue.String("2.x")}}
	var log string
	r.Options.Log = func(a, b string) { log = a + " " + b }
	e := r.ResolveDependency(a, "b")
	if e.Node != b || !b.Invalid || !strings.Contains(log, "requires b@'2.x'") {
		t.Fatal(e, log)
	}
}
func TestResolvePeers(t *testing.T) {
	root := NewNode()
	b := NewNode()
	b.Manifest.Set("version", jsvalue.String("1.0.0"))
	root.Dependencies = []Edge{{Name: "b", Node: b}}
	a := NewNode()
	a.Parent = root
	a.PeerDependencies = []Edge{{Name: "b", Range: jsvalue.String("2.x")}, {Name: "z", Range: jsvalue.String("1.x")}}
	r := &Resolver{}
	r.ResolvePeers(a)
	if !b.PeerInvalid || findEdge(a.Dependencies, "z").Range.Text != "1.x" {
		t.Fatal(b, a)
	}
}
func TestResolveDependencyDebugUnmet(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		var buf bytes.Buffer
		env := map[string]string{}
		if enabled {
			env["NODE_DEBUG"] = "read-installed"
		}
		r := Resolver{Logger: diag.NewLoggers(diag.Config{Env: env, Stderr: &buf, PID: 123})}
		parent := NewNode()
		parent.Manifest.Set("name", jsvalue.String("desk"))
		n := NewNode()
		n.Parent = parent
		n.Manifest.Set("name", jsvalue.String("desk"))
		n.Dependencies = []Edge{{Name: "missing", Range: jsvalue.String("1.x")}}
		edge := r.ResolveDependency(n, "missing")
		if edge.Node != nil || edge.Range.Text != "1.x" {
			t.Fatal(edge)
		}
		if enabled && (!strings.Contains(buf.String(), "find unmet parent=desk obj= desk") || !strings.Contains(buf.String(), `finding dep "missing" null`) || !strings.Contains(buf.String(), "unmet dep! desk missing@1.x")) || !enabled && buf.Len() != 0 {
			t.Fatal(buf.String())
		}
	}
}
