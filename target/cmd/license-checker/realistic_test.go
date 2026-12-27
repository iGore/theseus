package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/npmgraph"
	"theseus/license-checker/internal/records"
)

func TestManifestPathRelativeEvidence(t *testing.T) {
	dir := t.TempDir()
	stages := newLicenseStages()
	write := func(name, text string) {
		t.Helper()
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("package.json", `{"name":"app","version":"1.0.0","license":"MIT","path":"not-present"}`)
	get := func() []records.Record {
		t.Helper()
		result, err := npmgraph.NewResolver(nil, nil, stages.Engine, nil).Resolve(context.Background(), npmgraph.ResolveOptions{Start: dir, Dev: true})
		if err != nil {
			t.Fatal(err)
		}
		out, err := records.NewExtractor(records.OSEvidenceFS{}, stages.Classifier, stages.Candidates).Extract(result.Root, records.NewTable(), records.Options{BasePath: result.Root.Path})
		if err != nil {
			t.Fatal(err)
		}
		return out.Records
	}
	out := get()
	if !reflect.DeepEqual(out[0].Fields, []records.Field{{Key: "licenses", Value: "MIT"}, {Key: "path", Value: "not-present"}}) {
		t.Fatal(out)
	}
	write("package.json", `{"name":"app","version":"1.0.0","license":"MIT","dependencies":{"alpha":"1.0.0"}}`)
	write("node_modules/alpha/package.json", `{"name":"alpha","version":"1.0.0","license":"MIT"}`)
	write("node_modules/alpha/LICENSE", "Permission is hereby granted, free of charge, to any\n")
	out = get()
	if len(out) != 2 || !reflect.DeepEqual(out[1].Fields, []records.Field{{Key: "licenses", Value: "MIT"}, {Key: "path", Value: filepath.Join(dir, "node_modules/alpha")}, {Key: "licenseFile", Value: "node_modules/alpha/LICENSE"}}) {
		t.Fatal(out)
	}
}

func TestLicenseExecutable(t *testing.T) {
	root := t.TempDir()
	scan := filepath.Join(root, "scan")
	createRealisticFixture(t, scan)

	binary := filepath.Join(root, "license-checker")
	build := exec.Command("go", "build", "-o", binary, "./cmd/license-checker")
	build.Dir = "../.."
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v: %s", err, output)
	}

	cmd := exec.Command(binary, "--help")
	cmd.Dir = scan
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "FORCE_COLOR=0"}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("--help: %v", err)
	}
	if stdout.String() != "" || stderr.String() != helpText {
		t.Fatalf("--help stdout %q stderr %q", stdout.String(), stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	cmd = exec.Command(binary, "--start", scan, "--json", "--relativeLicensePath", "--customPath", filepath.Join(scan, "format.json"))
	cmd.Dir = scan
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "FORCE_COLOR=0"}
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("realistic scan: %v; stderr %q", err, stderr.String())
	}
	if want := realisticExpected(t, scan); stdout.String() != want || stderr.Len() != 0 {
		t.Fatalf("realistic scan stdout %q, want %q; stderr %q", stdout.String(), want, stderr.String())
	}
	var records map[string]struct {
		Licenses string `json:"licenses"`
	}
	// Most records have string licenses; beta's array is intentionally ignored.
	var decoded map[string]json.RawMessage
	if err := json.Unmarshal(stdout.Bytes(), &decoded); err != nil {
		t.Fatal(err)
	}
	records = make(map[string]struct {
		Licenses string `json:"licenses"`
	})
	for _, id := range []string{"alpha@1.0.0", "kappa@1.0.0", "local@1.0.0", "letter@1.0.0", "theta@1.0.0"} {
		var record struct {
			Licenses string `json:"licenses"`
		}
		if err := json.Unmarshal(decoded[id], &record); err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		records[id] = record
	}
	for id, want := range map[string]string{
		"alpha@1.0.0": "MIT OR ISC", "kappa@1.0.0": "Apache*",
		"local@1.0.0": "MIT*", "letter@1.0.0": "Custom: MY-LICENSE.md", "theta@1.0.0": "ISC*",
	} {
		if got := records[id].Licenses; got != want {
			t.Errorf("%s license = %q; want %q", id, got, want)
		}
	}

	stages := newLicenseStages()
	readFixture := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(scan, filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	classifications := []struct {
		name, input string
		want        jsvalue.Value
	}{
		{"alpha", "MIT OR ISC", jsvalue.NewValue("MIT OR ISC")},
		{"app", "MIT", jsvalue.NewValue("MIT")},
		{"deep", "BSD-3-Clause", jsvalue.NewValue("BSD-3-Clause")},
		{"gamma", "Apache-2.0", jsvalue.NewValue("Apache-2.0")},
		{"kappa README", readFixture("node_modules/kappa/README.md"), jsvalue.NewValue("Apache*")},
		{"letter", "See license in MY-LICENSE.md", jsvalue.NewValue("Custom: MY-LICENSE.md")},
		{"local URL", "https://license.example/terms", jsvalue.NewValue("Custom: https://license.example/terms")},
		{"local LICENSE", readFixture("node_modules/local/LICENSE"), jsvalue.NewValue("MIT*")},
		{"mono", "unrecognized terms", jsvalue.NewValue(nil)},
		{"shared", "ISC", jsvalue.NewValue("ISC")},
		{"spare", "Public Domain", jsvalue.NewValue("Public Domain")},
		{"theta", "unknown declaration", jsvalue.NewValue(nil)},
		{"theta COPYING", readFixture("node_modules/theta/COPYING"), jsvalue.NewValue("ISC*")},
	}
	for _, tc := range classifications {
		t.Run(tc.name, func(t *testing.T) {
			got, err := stages.Classifier.Classify(jsvalue.NewValue(tc.input))
			if err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("Classify(%q) = %#v, %v; want %#v", tc.input, got, err, tc.want)
			}
		})
	}
	candidates := []struct {
		name     string
		in, want []string
	}{
		{"six buckets", []string{"COPYING", "LICENCE.txt", "LICENSE-MIT", "LICENSE", "README.md", "license-other.txt", "LICENCE-APACHE", "unrelated"}, []string{"LICENSE", "LICENSE-MIT", "LICENCE.txt", "LICENCE-APACHE", "COPYING", "README.md"}},
		{"empty", []string{}, []string{}},
		{"alpha", []string{"LICENSE", "NOTICE.txt", "package.json"}, []string{"LICENSE"}},
		{"kappa", []string{"README.md", "package.json"}, []string{"README.md"}},
		{"local", []string{"LICENSE", "package.json"}, []string{"LICENSE"}},
		{"theta", []string{"LICENSE", "COPYING", "package.json"}, []string{"LICENSE", "COPYING"}},
	}
	for _, tc := range candidates {
		t.Run(tc.name, func(t *testing.T) {
			got := stages.Candidates.Select(tc.in)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("Select(%q) = %q; want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestCustomFormatExecutable(t *testing.T) {
	root := t.TempDir()
	scan := filepath.Join(root, "scan")
	createRealisticFixture(t, scan)
	info, err := os.Stat(filepath.Join(scan, "node_modules", "theta", "LICENSE"))
	if err != nil || !info.IsDir() {
		t.Fatalf("theta LICENSE directory: %v", err)
	}

	binary := filepath.Join(root, "license-checker")
	build := exec.Command("go", "build", "-o", binary, "./cmd/license-checker")
	build.Dir = "../.."
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v: %s", err, output)
	}

	format := filepath.Join(scan, "format.json")
	if err := os.WriteFile(format, []byte("null\n"), 0644); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) (string, string, int) {
		t.Helper()
		cmd := exec.Command(binary, args...)
		cmd.Dir = scan
		cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "FORCE_COLOR=0"}
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		if err == nil {
			return stdout.String(), stderr.String(), 0
		}
		exitErr, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("run: %v", err)
		}
		return stdout.String(), stderr.String(), exitErr.ExitCode()
	}
	stdout, stderr, status := run("--start", scan, "--json", "--no-color", "--customPath", format)
	if status != 1 || stdout != "" || stderr != "TypeError: Cannot read properties of null (reading 'repository')\n" {
		t.Fatalf("null format: status %d stdout %q stderr %q", status, stdout, stderr)
	}

	const fourFields = "{\"description\":\"n/a\",\"audit\":\"unset\",\"licenseModified\":\"no\",\"publisher\":false}\n"
	if err := os.WriteFile(format, []byte(fourFields), 0644); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, status = run("--help", "--customPath", format)
	if status != 0 || stdout != "" || stderr != helpText {
		t.Fatalf("help: status %d stdout %q stderr %q", status, stdout, stderr)
	}
}

// realisticExpected is the F-009 specification example used by TestParsedExecutable.
func realisticExpected(t *testing.T, dir string) string {
	t.Helper()
	encoded, err := json.Marshal(dir)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(realisticJSON, "/scan", string(encoded[1:len(encoded)-1])) + "\n\n"
}

const realisticJSON = `{
  "alpha@1.0.0": {
    "licenses": "MIT OR ISC",
    "repository": "https://code.example/alpha",
    "url": "https://author.example",
    "email": "a@example.org",
    "description": "n/a",
    "audit": "checked",
    "licenseModified": "no",
    "path": "/scan/node_modules/alpha",
    "licenseFile": "node_modules/alpha/LICENSE",
    "licenseText": "Copyright (c) Alpha\n\nCopyright (c) Other\n\nLicense \"body\"",
    "copyright": "Copyright (c) Alpha*",
    "noticeFile": "node_modules/alpha/NOTICE.txt"
  },
  "app@1.0.0": {
    "licenses": "MIT",
    "description": "Root application",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan"
  },
  "beta@1.0.0": {
    "licenses": [
      "BSD-3-Clause",
      "Public Domain",
      "MIT"
    ],
    "url": "https://beta.example",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/beta"
  },
  "deep@1.0.0": {
    "licenses": "BSD-3-Clause",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/alpha/node_modules/deep"
  },
  "devtool@1.0.0": {
    "licenses": "ISC",
    "description": "n/a",
    "licenseModified": "no",
    "path": "/scan/node_modules/devtool"
  },
  "gamma@1.0.0": {
    "licenses": "UNLICENSED",
    "private": true,
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/gamma"
  },
  "kappa@1.0.0": {
    "licenses": "Apache*",
    "description": "Apache License",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/kappa",
    "licenseFile": "node_modules/kappa/README.md",
    "licenseText": "Apache License\n\nAutomatic detection."
  },
  "letter@1.0.0": {
    "licenses": "Custom: MY-LICENSE.md",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/letter"
  },
  "local@1.0.0": {
    "licenses": "MIT*",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/local",
    "licenseFile": "node_modules/local/LICENSE",
    "licenseText": "Permission is hereby granted, free of charge, to any"
  },
  "mono@1.0.0": {
    "licenses": "UNKNOWN",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/mono"
  },
  "shared@1.0.0": {
    "licenses": "ISC",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/shared"
  },
  "spare@1.0.0": {
    "licenses": "Public Domain",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/spare"
  },
  "theta@1.0.0": {
    "licenses": "ISC*",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/theta"
  }
}`
