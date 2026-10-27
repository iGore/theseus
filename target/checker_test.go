package licensechecker_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	checker "theseus.local/licensechecker"
	"theseus.local/licensechecker/model"
)

func manifest(t *testing.T, root, sub, body string) {
	t.Helper()
	p := filepath.Join(root, sub)
	if err := os.MkdirAll(p, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p, "package.json"), []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
}
func TestPublicConstructionScanStateAndOptions(t *testing.T) {
	root := t.TempDir()
	var out, stderr bytes.Buffer
	env := checker.Environment{CWD: root, Stdout: &out, Stderr: &stderr, Env: map[string]string{}, Argv: []string{"node", "tool"}}
	c := checker.New(env) // No manifest exists yet: construction must not scan.
	if out.Len() != 0 || stderr.Len() != 0 {
		t.Fatal("constructor effects")
	}
	manifest(t, root, "", `{"name":"app","version":"1.0.0","license":"MIT","dependencies":{"a":"*"}}`)
	manifest(t, root, "node_modules/a", `{"name":"a","version":"1.0.0","license":"ISC","dependencies":{"b":"*"}}`)
	manifest(t, root, "node_modules/a/node_modules/b", `{"name":"b","version":"1.0.0","license":"BSD-2-Clause"}`)
	bag := model.NewObject()
	bag.Set("start", model.String(root))
	bag.Set("direct", model.Bool(true))
	result, err := c.Scan(context.Background(), checker.ScanOptions{Values: bag})
	if err != nil || result.CallbackErr != nil || !reflect.DeepEqual(result.Records.Keys(), []string{"a@1.0.0", "app@1.0.0", "b@1.0.0"}) {
		t.Fatal(result, err)
	}
	if bag.Get("direct").Kind() != model.BoolKind || bag.Get("color").Kind() != model.UndefinedKind {
		t.Fatal("callable defaults")
	}
	bag.Set("direct", model.Number(0))
	result, err = c.Scan(context.Background(), checker.ScanOptions{Values: bag})
	if err != nil || !reflect.DeepEqual(result.Records.Keys(), []string{"a@1.0.0", "app@1.0.0"}) {
		t.Fatal(result, err)
	}
	manifest(t, root, "node_modules/a", `{"name":"a","version":"2.0.0","license":"MIT"}`)
	result, err = c.Scan(context.Background(), checker.ScanOptions{Values: bag})
	if err != nil || result.Records.Get("a@2.0.0").Kind() != model.ObjectKind || result.Records.Get("a@1.0.0").Kind() != model.UndefinedKind {
		t.Fatal("stale cache", result, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	result, err = c.Scan(ctx, checker.ScanOptions{Values: bag})
	if !errors.Is(err, context.Canceled) || result.Records != nil {
		t.Fatal(result, err)
	}
	for _, instance := range []*checker.Checker{c, checker.New(env)} {
		result, err = instance.Scan(context.Background(), checker.ScanOptions{Values: bag})
		if err != nil || result.CallbackErr != nil {
			t.Fatal(result, err)
		}
	}
}

func TestPublicCustomPathMutationAndTerminal(t *testing.T) {
	root := t.TempDir()
	var out, stderr bytes.Buffer
	manifest(t, root, "", `{"name":"app","version":"1.0.0","license":"MIT"}`)
	if err := os.WriteFile(filepath.Join(root, "format.json"), []byte(`{"path":false,"extra":"default"}`), 0644); err != nil {
		t.Fatal(err)
	}
	c := checker.New(checker.Environment{CWD: root, Stdout: &out, Stderr: &stderr})
	o := model.NewObject()
	o.Set("start", model.String(root))
	o.Set("customPath", model.String("format.json"))
	r, err := c.Scan(context.Background(), checker.ScanOptions{Values: o})
	if err != nil || !model.StrictEqual(r.CustomFormat, o.Get("customFormat")) || r.Records.Get("app@1.0.0").Object().Get("extra").String() != "default" {
		t.Fatal(r, err)
	}
	o.Set("exclude", model.String(","))
	r, err = c.Scan(context.Background(), checker.ScanOptions{Values: o})
	var fault *model.Fault
	if !errors.As(err, &fault) || fault.Kind != "Type" || r.Records != nil || r.CallbackErr != nil {
		t.Fatal(r, err)
	}
	o.Delete("exclude")
	o.Set("onlyunknown", model.Bool(true))
	r, err = c.Scan(context.Background(), checker.ScanOptions{Values: o})
	if err != nil || r.CallbackErr == nil || r.CallbackErr.Error() != "No packages found in this path.." || r.Records == nil || len(r.Records.Keys()) != 0 {
		t.Fatal("callback envelope", r, err)
	}
	o.Delete("onlyunknown")
	o.Set("failOn", model.String("MIT"))
	r, err = c.Scan(context.Background(), checker.ScanOptions{Values: o})
	var exit *model.PolicyExit
	if !errors.As(err, &exit) || !exit.Emitted || r.Records != nil || stderr.Len() == 0 || out.Len() != 0 {
		t.Fatal(r, err)
	}
}

func TestPublicStackSparseAndRepeated(t *testing.T) {
	s := checker.NewStack()
	calls := 0
	a := s.Add(func(args []model.Value) (model.Value, error) {
		if len(args) != 2 {
			t.Fatal(args)
		}
		return args[1], nil
	})
	b := s.Add(func(args []model.Value) (model.Value, error) { return model.Undefined(), nil })
	if err := b(model.String("error")); err != nil {
		t.Fatal(err)
	}
	s.Done(func(e model.Value, r *model.Array, data model.Value) {
		calls++
		if data.String() != "data" {
			t.Fatal(data)
		}
		if _, ok := e.Array().LookupIndex(0); ok {
			t.Fatal("error hole densified")
		}
		if _, ok := r.LookupIndex(1); !ok {
			t.Fatal("present undefined lost")
		}
	}, model.String("data"))
	if calls != 0 {
		t.Fatal("premature done")
	}
	if err := a(model.Null(), model.String("result")); err != nil {
		t.Fatal(err)
	}
	s.Test()
	if calls != 2 {
		t.Fatal(calls)
	}
}

func TestPublicLinkLifecycleAndSnapshot(t *testing.T) {
	root, target := t.TempDir(), t.TempDir()
	var stdout, stderr bytes.Buffer
	manifest(t, root, "", `{"name":"app","version":"1.0.0","license":"MIT","dependencies":{"linked":"*"}}`)
	manifest(t, target, "", `{"name":"linked","version":"1.0.0","license":"ISC"}`)
	if err := os.MkdirAll(filepath.Join(root, "node_modules"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(root, "node_modules/linked")); err != nil {
		t.Fatal(err)
	}
	env := checker.Environment{CWD: root, Env: map[string]string{}, Stdout: &stdout, Stderr: &stderr}
	c := checker.New(env)
	env.Env["DEBUG"] = "*" // constructor owns a snapshot
	o := model.NewObject()
	o.Set("start", model.String(root))
	for _, version := range []string{"1.0.0", "2.0.0"} {
		manifest(t, target, "", `{"name":"linked","version":"`+version+`","license":"ISC"}`)
		r, err := c.Scan(context.Background(), checker.ScanOptions{Values: o})
		if err != nil || r.CallbackErr != nil {
			t.Fatal(r, err)
		}
		if !reflect.DeepEqual(r.Records.Keys(), []string{"app@1.0.0", "linked@" + version}) {
			t.Fatal(r.Records.Keys())
		}
		if r.Records.Get("linked@"+version).Object().Get("path").String() != filepath.Join(root, "node_modules/linked") {
			t.Fatal("link path spelling")
		}
	}
	// Missing README/repository/description normalizer warnings are not emitted
	// by the installed reader's nil sink. Neither their suppression nor debug
	// state can leak in from the caller's later environment mutation.
	if stdout.Len() != 0 || stderr.Len() != 0 {
		t.Fatal(stdout.String(), stderr.String())
	}
}
