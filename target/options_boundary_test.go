package licensechecker_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	checker "theseus.local/licensechecker"
	"theseus.local/licensechecker/model"
)

func TestPublicParserConfigResolverDeriveRenderExport(t *testing.T) {
	root := t.TempDir()
	var out, stderr bytes.Buffer
	manifest(t, root, "", `{"name":"pkg","version":"1.0.0","license":"MIT","description":"actual"}`)
	for name, text := range map[string]string{"LICENSE": "  \"A\"\r\nB\rC  ", "format.json": `{"description":"fallback","licenseText":"projected"}`} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	c := checker.New(checker.Environment{CWD: root, Stdout: &out, Stderr: &stderr})
	empty := model.NewObject()
	if _, err := c.Scan(context.Background(), checker.ScanOptions{Values: empty}); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"start", "color", "direct"} {
		if _, present := empty.Lookup(key); present {
			t.Fatalf("implicit %s", key)
		}
	}
	for _, mode := range []string{"csv", "json"} {
		p, err := c.Parse([]string{"node", "tool", "--start", root, "--no-color", "--" + mode, "--relativeLicensePath", "--unknown", "--customPath", "format.json"})
		if err != nil {
			t.Fatal(err)
		}
		r, err := c.Scan(context.Background(), checker.ScanOptions{Values: p.Values})
		if err != nil || r.CallbackErr != nil {
			t.Fatal(r, err)
		}
		if !model.StrictEqual(r.CustomFormat, p.Values.Get("customFormat")) {
			t.Fatal("effective format identity")
		}
		fields := r.Records.Get("pkg@1.0.0").Object()
		want := "\"A\"\r\nB\rC"
		if mode == "csv" {
			want = "'A' B C"
		}
		if fields.Get("licenseText").String() != want || fields.Get("licenseFile").String() != "LICENSE" || fields.Get("path").String() != root || fields.Get("dependencyPath").String() != root || fields.Get("description").String() != "actual" {
			t.Fatal(fields.Keys(), fields.Get("licenseText"))
		}
		csv, err := c.AsCSV(r.Records, r.CustomFormat, model.Undefined())
		if err != nil || !bytes.Contains([]byte(csv), []byte(want)) {
			t.Fatal(csv, err)
		}
		if err = c.AsFiles(context.Background(), r.Records, "export-"+mode); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(filepath.Join(root, "export-"+mode, "pkg@1.0.0-LICENSE.txt"))
		if err != nil || !bytes.Equal(got, []byte("  \"A\"\r\nB\rC  ")) {
			t.Fatal(got, err)
		}
	}
	if out.Len() != 0 || stderr.Len() != 0 {
		t.Fatal("callable helper stream effects", out.String(), stderr.String())
	}
}
