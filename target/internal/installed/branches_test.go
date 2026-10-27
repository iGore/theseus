package installed

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"testing"
	"theseus.local/licensechecker/model"
)

func TestDepthRule(t *testing.T) {
	d := t.TempDir()
	pkg(t, d, "", `{"name":"r","version":"1.0.0","dependencies":{"a":"*"}}`)
	pkg(t, d, "node_modules/a", `{"name":"a","version":"1.0.0","dependencies":{"b":"*"}}`)
	pkg(t, d, "node_modules/a/node_modules/b", `{"name":"b","version":"1.0.0"}`)
	for _, x := range []struct {
		depth model.Value
		cut   bool
	}{{model.Undefined(), false}, {model.Bool(true), false}, {model.Number(0), true}, {model.Number(-1), true}, {model.Number(math.NaN()), false}, {model.Number(math.Inf(1)), false}, {model.Number(1), false}} {
		n, e := resolver(d).Resolve(context.Background(), model.ResolveOptions{Start: model.String(d), Depth: x.depth})
		if e != nil {
			t.Fatal(e)
		}
		a := child(t, n, "a")
		if x.cut {
			if child(t, a, "a") != a {
				t.Fatal("parent-as-child not retained")
			}
			if _, ok := a.Dependency("b"); ok {
				t.Fatal("declarations not cleared")
			}
		} else {
			_ = child(t, a, "b")
		}
	}
}
func TestLinkStopScopedAndInvalid(t *testing.T) {
	d := t.TempDir()
	outside := t.TempDir()
	pkg(t, d, "", `{"name":"r","version":"1.0.0","dependencies":{"a":"*","@scope/p":"^2","tag":"latest"}}`)
	pkg(t, outside, "", `{"name":"a","version":"1.0.0","dependencies":{"tag":"*"}}`)
	pkg(t, d, "node_modules/@scope/p", `{"name":"@scope/p","version":"1.0.0"}`)
	pkg(t, d, "node_modules/tag", `{"name":"tag","version":"1.0.0"}`)
	if e := os.Symlink(outside, filepath.Join(d, "node_modules/a")); e != nil {
		t.Fatal(e)
	}
	n, e := resolver(d).Resolve(context.Background(), model.ResolveOptions{Start: model.String(d), Dev: true})
	if e != nil {
		t.Fatal(e)
	}
	a := child(t, n, "a")
	if !a.Link || a.Parent != nil {
		t.Fatal("link parent")
	}
	if edge, _ := a.Dependency("tag"); edge.Node != nil {
		t.Fatal("link crossed ancestor")
	}
	if !child(t, n, "@scope/p").Invalid || child(t, n, "tag").Invalid {
		t.Fatal("range vs tag validation")
	}
}
func TestSyntheticRootCancellationAndMissingPath(t *testing.T) {
	d := t.TempDir()
	pkg(t, d, "node_modules/a", `{"name":"a","version":"1.0.0"}`)
	r := resolver(d)
	n, e := r.Resolve(context.Background(), model.ResolveOptions{Start: model.String(d)})
	if e != nil || n == nil || child(t, n, "a").Extraneous {
		t.Fatal("synthetic ANY", e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e = r.Resolve(ctx, model.ResolveOptions{Start: model.String(d)}); e == nil {
		t.Fatal("cancel lost")
	}
	n, e = r.Resolve(context.Background(), model.ResolveOptions{Start: model.String(filepath.Join(d, "absent"))})
	if n != nil || e != nil {
		t.Fatal("next failure must be unusable graph/null error", n, e)
	}
	n, e = r.Resolve(context.Background(), model.ResolveOptions{Start: model.String(d)})
	if n == nil || e != nil {
		t.Fatal("retry", e)
	}
}
