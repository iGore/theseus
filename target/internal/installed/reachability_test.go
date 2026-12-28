package installed

import (
	"bytes"
	"strings"
	"testing"
	"theseus/license-checker/internal/diag"
	"theseus/license-checker/internal/jsvalue"
)

func TestMarkRequired(t *testing.T) {
	root := NewNode()
	root.Root = true
	root.Extraneous = true
	root.RealName = "root"
	root.Dependencies = []Edge{{Name: "root", Node: root}}
	root.OriginalDependencies = []Edge{{Name: "root", Range: jsvalue.String("*")}}
	r := &Resolver{}
	r.MarkRequired(root, true)
	if root.Extraneous {
		t.Fatal("root")
	}
	a := NewNode()
	extra := NewNode()
	extra.Extraneous = true
	a.Manifest.Set("devDependencies", jsvalue.ObjectValue(func() *jsvalue.Object { x := jsvalue.NewObject(); x.Set("extra", jsvalue.String("1.x")); return x }()))
	a.Dependencies = []Edge{{Name: "extra", Node: extra}}
	r.MarkRequired(a, true)
	if !extra.Extraneous {
		t.Fatal("ordinary dev")
	}
}
func TestMarkRequiredDebug(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		var buf bytes.Buffer
		env := map[string]string{}
		if enabled {
			env["NODE_DEBUG"] = "read-installed"
		}
		r := Resolver{Logger: diag.NewLoggers(diag.Config{Env: env, Stderr: &buf, PID: 123})}
		n := NewNode()
		n.Root = true
		n.Extraneous = true
		n.RealName = "desk"
		n.Manifest.Set("_id", jsvalue.String("desk@1.0.0"))
		n.Dependencies = []Edge{{Name: "desk", Node: n}}
		n.OriginalDependencies = []Edge{{Name: "desk", Node: n}}
		r.MarkRequired(n, true)
		if n.Extraneous {
			t.Fatal("still extraneous")
		}
		if enabled && (!strings.Contains(buf.String(), "not extraneous desk@1.0.0") || !strings.Contains(buf.String(), "[Circular]")) || !enabled && buf.Len() != 0 {
			t.Fatal(buf.String())
		}
	}
}
