package licensechecker_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	checker "theseus.local/licensechecker"
	"theseus.local/licensechecker/model"
)

func TestPublicDeriveCurrentNodeAndOriginalArgs(t *testing.T) {
	root := t.TempDir()
	c := checker.New(checker.Environment{CWD: root})
	if err := os.WriteFile(filepath.Join(root, "LICENSE"), []byte("\"A\"\r\nB\rC"), 0600); err != nil {
		t.Fatal(err)
	}
	n := model.NewObject()
	n.Set("path", model.String(root))
	n.Set("license", model.String("MIT"))
	n.Set("private", model.Bool(true))
	for _, tt := range []struct {
		args *model.Object
		want string
	}{{nil, "'A' B C"}, {model.NewObject(), "\"A\"\r\nB\rC"}} {
		r, err := c.Derive(context.Background(), model.NewNode(n), checker.DeriveOptions{CustomFormat: model.ObjectValue(model.NewObject()), BasePath: model.String(root), OriginalArgs: tt.args})
		if err != nil || r.Get("licenses").String() != "MIT" || r.Get("licenseFile").String() != "LICENSE" || r.Get("licenseText").String() != tt.want {
			t.Fatal(r, err)
		}
		if err = c.NormalizeRecord(r, model.Undefined(), model.Undefined()); err != nil || r.Get("licenses").String() != "UNLICENSED" {
			t.Fatal(r, err)
		}
	}
	if v, err := c.Classify(model.String("MIT")); err != nil || v.String() != "MIT" {
		t.Fatal(v, err)
	}
	if v, err := c.Classify(model.Null()); err != nil || v.String() != "Undefined" {
		t.Fatal(v, err)
	}
	if !reflect.DeepEqual(c.LicenseFiles([]string{"README.md", "LICENSE"}), []string{"LICENSE", "README.md"}) {
		t.Fatal("candidate priority")
	}
	if _, err := c.Derive(context.Background(), nil, checker.DeriveOptions{}); err == nil {
		t.Fatal("missing node accepted")
	}
	for _, format := range []model.Value{model.ObjectValue(model.NewObject()), model.ArrayValue(model.NewArray()), model.ErrorValue("configuration data")} {
		r, err := c.Derive(context.Background(), model.NewNode(n), checker.DeriveOptions{CustomFormat: format})
		if err != nil || r.Get("licenseText").String() != "'A' B C" {
			t.Fatal("truthy format work gate", r, err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := c.Derive(ctx, model.NewNode(n), checker.DeriveOptions{}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
