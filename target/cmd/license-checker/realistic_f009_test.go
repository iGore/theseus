package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func TestRenderRealisticFixture(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte("{\"name\":\"edge\",\"version\":\"1.0.0\",\"licenses\":[\"hasOwnProperty\"]}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	var out, errout bytes.Buffer
	code := run([]string{"--start", dir, "--json", "--summary", "--no-color"}, &out, &errout)
	path, _ := json.Marshal(dir)
	want := "{\n  \"edge@1.0.0\": {\n    \"licenses\": \"hasOwnProperty\",\n    \"path\": " + string(path) + "\n  }\n}\n\n"
	if code != 0 || out.String() != want || errout.Len() != 0 {
		t.Fatalf("status %d stdout %q stderr %q", code, out.String(), errout.String())
	}
}

func TestRenderCompleteScanF009(t *testing.T) {
	root := scanFixtureF009(t)
	for _, tc := range []struct {
		name, heading string
		flags         []string
		lf            bool
	}{
		{"json", "### JSON\n", []string{"--json"}, true},
		{"tree", "### Tree\n", nil, true},
		{"summary", "### Summary\n", []string{"--summary"}, true},
		{"csv", "### CSV custom\n", []string{"--csv"}, false},
		{"markdown", "### Markdown custom\n", []string{"--markdown"}, true},
		{"collision", "### Mixed flags: complete collision output", []string{"--json", "--csv", "--markdown", "--summary"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := []string{"--start", root, "--relativeLicensePath", "--customPath", filepath.Join(root, "format.json"), "--no-color"}
			args = append(args, tc.flags...)
			var out, stderr bytes.Buffer
			code := run(args, &out, &stderr)
			want := specReportF009(t, tc.heading, tc.lf, root) + "\n"
			if code != 0 || stderr.Len() != 0 || out.String() != want {
				t.Fatalf("status %d stderr %q\ngot %q\nwant %q", code, stderr.String(), out.String(), want)
			}
		})
	}
	if err := os.WriteFile(filepath.Join(root, "node_modules/beta/package.json"), []byte("{\"name\":\"beta\",\"version\":\"1.0.0\",\"url\":{\"web\":\"https://beta.example\"},\"licenses\":[\"hasOwnProperty\"]}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	base := []string{"--start", root, "--relativeLicensePath", "--customPath", filepath.Join(root, "format.json"), "--no-color"}
	var out, stderr bytes.Buffer
	if code := run(append(append([]string{}, base...), "--summary"), &out, &stderr); code != 1 || out.Len() != 0 || stderr.String() != "TypeError: obj.hasOwnProperty is not a function\n" {
		t.Fatalf("status %d stdout %q stderr %q", code, out.String(), stderr.String())
	}
	out.Reset()
	stderr.Reset()
	code := run(append(append([]string{}, base...), "--json"), &out, &stderr)
	want := specReportF009(t, "**Opposite-format success:**", true, root) + "\n"
	if code != 0 || stderr.Len() != 0 || out.String() != want {
		t.Fatalf("status %d stderr %q\ngot %q\nwant %q", code, stderr.String(), out.String(), want)
	}
}

func TestRenderReportSelection(t *testing.T) {
	table := records.NewTable()
	table.Set(records.Record{ID: "edge@1.0.0", Fields: []records.Field{{Key: "licenses", Value: "hasOwnProperty"}, {Key: "path", Value: "/render-error"}}})
	opts := jsvalue.NewObject()
	opts.Set("json", jsvalue.NewValue(true))
	opts.Set("summary", jsvalue.NewValue(true))
	got, err := renderReport(table, opts, jsvalue.Undefined)
	want := "{\n  \"edge@1.0.0\": {\n    \"licenses\": \"hasOwnProperty\",\n    \"path\": \"/render-error\"\n  }\n}\n"
	if got != want || err != nil {
		t.Fatalf("%q %v", got, err)
	}
	opts.Set("json", jsvalue.NewValue(false))
	if got, err = renderReport(table, opts, jsvalue.Undefined); got != "" || err == nil || err.Error() != "TypeError: obj.hasOwnProperty is not a function" {
		t.Fatalf("%q %v", got, err)
	}
}
