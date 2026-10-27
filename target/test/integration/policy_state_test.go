package integration

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	checker "theseus.local/licensechecker"
	"theseus.local/licensechecker/model"
)

func TestPublicPolicyStateNeverLeaksBetweenScans(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"p","version":"1.0.0","license":"MIT"}`), 0600); err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	env := checker.Environment{CWD: dir, Stdout: &out, Stderr: &stderr}
	first := checker.New(env)
	for _, c := range []*checker.Checker{first, first, checker.New(env)} {
		bag := model.NewObject()
		bag.Set("start", model.String(dir))
		bag.Set("failOn", model.String("MIT"))
		bag.Set("onlyAllow", model.String("MIT"))
		_, err := c.Scan(context.Background(), checker.ScanOptions{Values: bag})
		var exit *model.PolicyExit
		if !errors.As(err, &exit) || !exit.Emitted {
			t.Fatal("callable failOn priority", err)
		}
		bag.Delete("failOn")
		bag.Delete("onlyAllow")
		bag.Set("packages", model.String("absent@1"))
		r, err := c.Scan(context.Background(), checker.ScanOptions{Values: bag})
		if err != nil || r.CallbackErr != nil || len(r.Records.Keys()) != 0 {
			t.Fatal("later-empty retained stale policy", r, err)
		}
		bag.Delete("packages")
		r, err = c.Scan(context.Background(), checker.ScanOptions{Values: bag})
		if err != nil || r.CallbackErr != nil || len(r.Records.Keys()) != 1 {
			t.Fatal("scan state leaked", r, err)
		}
	}
}
