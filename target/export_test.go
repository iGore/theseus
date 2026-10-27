package licensechecker_test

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

func TestPublicExportRawEmptyMissingAndCancellation(t *testing.T) {
	root := t.TempDir()
	var out, stderr bytes.Buffer
	c := checker.New(checker.Environment{CWD: root, Stdout: &out, Stderr: &stderr})
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
		t.Fatal("constructor IO", err)
	}
	if err := c.AsFiles(context.Background(), model.NewObject(), "empty"); err != nil {
		t.Fatal(err)
	}
	if stat, err := os.Stat(filepath.Join(root, "empty")); err != nil || !stat.IsDir() {
		t.Fatal(err)
	}
	want, err := os.ReadFile("../specs/fixtures/source-derived/exports/input/LICENSE.bin")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(root, "LICENSE"), want, 0600); err != nil {
		t.Fatal(err)
	}
	r, fields := model.NewObject(), model.NewObject()
	fields.Set("licenseFile", model.String("LICENSE"))
	r.Set("@scope/pkg@1.0.0", model.ObjectValue(fields))
	r.Set("missing@1", model.ObjectValue(model.NewObject()))
	if err = c.AsFiles(context.Background(), r, "licenses"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(root, "licenses/@scope/pkg@1.0.0-LICENSE.txt"))
	if err != nil || !bytes.Equal(got, want) {
		t.Fatal(got, err)
	}
	if out.Len() != 0 || stderr.String() != "no license file found for: missing@1\n" {
		t.Fatal(out.String(), stderr.String())
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err = c.AsFiles(ctx, r, "cancelled"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err = os.Stat(filepath.Join(root, "cancelled")); !os.IsNotExist(err) {
		t.Fatal("cancelled mkdir", err)
	}
}
