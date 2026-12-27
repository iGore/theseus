package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestExecutableReportExamples(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "license-checker")
	build := exec.Command("go", "build", "-o", bin, ".")
	if data, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, data)
	}
	root := filepath.Join(dir, "render-error")
	if err := os.Mkdir(root, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "package.json"), []byte("{\"name\":\"edge\",\"version\":\"1.0.0\",\"licenses\":[\"hasOwnProperty\"]}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	runBin := func(args ...string) (string, string, int) {
		t.Helper()
		cmd := exec.Command(bin, args...)
		var out, stderr bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &stderr
		err := cmd.Run()
		code := 0
		if err != nil {
			if ex, ok := err.(*exec.ExitError); ok {
				code = ex.ExitCode()
			} else {
				t.Fatal(err)
			}
		}
		return out.String(), stderr.String(), code
	}
	path, _ := json.Marshal(root)
	want := "{\n  \"edge@1.0.0\": {\n    \"licenses\": \"hasOwnProperty\",\n    \"path\": " + string(path) + "\n  }\n}\n\n"
	out, stderr, code := runBin("--start", root, "--json", "--summary", "--no-color")
	if out != want || stderr != "" || code != 0 {
		t.Fatalf("%q %q %d", out, stderr, code)
	}
	output := filepath.Join(dir, "report")
	copies := filepath.Join(dir, "copies")
	out, stderr, code = runBin("--start", root, "--summary", "--no-color", "--out", output, "--files", copies)
	if out != "" || stderr != "TypeError: obj.hasOwnProperty is not a function\n" || code != 1 {
		t.Fatalf("%q %q %d", out, stderr, code)
	}
	for _, name := range []string{output, copies} {
		if _, err := os.Stat(name); !os.IsNotExist(err) {
			t.Fatalf("%s: %v", name, err)
		}
	}
	out, stderr, code = runBin("--help")
	if out != "" || stderr != helpText || code != 0 {
		t.Fatalf("%q %q %d", out, stderr, code)
	}
	scan := scanFixtureF009(t)
	for _, tc := range []struct {
		name, heading string
		flags         []string
		lf, custom    bool
	}{
		{"json", "### JSON\n", []string{"--json"}, true, true},
		{"tree", "### Tree\n", nil, true, true},
		{"summary", "### Summary\n", []string{"--summary"}, true, true},
		{"csv-custom", "### CSV custom\n", []string{"--csv"}, false, true},
		{"markdown-custom", "### Markdown custom\n", []string{"--markdown"}, true, true},
		{"collision", "### Mixed flags: complete collision output", []string{"--json", "--csv", "--markdown", "--summary"}, true, true},
		{"csv-default", "**Default CSV**,", []string{"--csv"}, false, false},
		{"markdown-default", "**Default Markdown**,", []string{"--markdown"}, true, false},
		{"csv-default-prefix", "**Default CSV with truthy prefix**", []string{"--csv", "--csvComponentPrefix", "local-audit"}, false, false},
		{"csv-custom-prefix", "**Custom CSV with truthy prefix**", []string{"--csv", "--csvComponentPrefix", "local-audit"}, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := []string{"--start", scan, "--relativeLicensePath", "--no-color"}
			if tc.custom {
				args = append(args, "--customPath", filepath.Join(scan, "format.json"))
			}
			args = append(args, tc.flags...)
			out, stderr, code := runBin(args...)
			want := specReportF009(t, tc.heading, tc.lf, scan) + "\n"
			if code != 0 || stderr != "" || out != want {
				t.Fatalf("status %d stderr %q\ngot %q\nwant %q", code, stderr, out, want)
			}
			file := filepath.Join(t.TempDir(), "absent", "report")
			fileArgs := append(append([]string{}, args...), "--out", file)
			out, stderr, code = runBin(fileArgs...)
			got, readErr := os.ReadFile(file)
			want = specReportF009(t, tc.heading, tc.lf, scan)
			if code != 0 || stderr != "" || out != "" || readErr != nil || string(got) != want {
				t.Fatalf("status %d stdout %q stderr %q read %v\ngot %q\nwant %q", code, out, stderr, readErr, got, want)
			}
		})
	}
	if err := os.WriteFile(filepath.Join(scan, "node_modules/beta/package.json"), []byte("{\"name\":\"beta\",\"version\":\"1.0.0\",\"url\":{\"web\":\"https://beta.example\"},\"licenses\":[\"hasOwnProperty\"]}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	base := []string{"--start", scan, "--relativeLicensePath", "--customPath", filepath.Join(scan, "format.json"), "--no-color"}
	dest := filepath.Join(t.TempDir(), "absent", "report")
	args := append(append([]string{}, base...), "--summary", "--out", dest)
	out, stderr, code = runBin(args...)
	if out != "" || stderr != "TypeError: obj.hasOwnProperty is not a function\n" || code != 1 {
		t.Fatalf("%q %q %d", out, stderr, code)
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatalf("destination %v", err)
	}
	args = append(append([]string{}, base...), "--json")
	out, stderr, code = runBin(args...)
	mutated := specReportF009(t, "**Opposite-format success:**", true, scan)
	if out != mutated+"\n" || stderr != "" || code != 0 {
		t.Fatalf("status %d stderr %q\ngot %q\nwant %q", code, stderr, out, mutated+"\n")
	}
	args = append(args, "--out", dest)
	out, stderr, code = runBin(args...)
	data, err := os.ReadFile(dest)
	if out != "" || stderr != "" || code != 0 || err != nil || string(data) != mutated {
		t.Fatalf("status %d stdout %q stderr %q read %v\ngot %q\nwant %q", code, out, stderr, err, data, mutated)
	}
}
