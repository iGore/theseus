package main

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func outputSpecF010(t *testing.T, heading string, newline bool, root string) string {
	t.Helper()
	b, err := os.ReadFile("../../../specs/output-delivery/SPEC.md")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	i := strings.Index(s, heading)
	if i < 0 {
		t.Fatal(heading)
	}
	s = s[i:]
	i = strings.Index(s, "```")
	if i < 0 {
		t.Fatal(heading)
	}
	s = s[i+3:]
	i = strings.IndexByte(s, '\n')
	if i < 0 {
		t.Fatal(heading)
	}
	s = s[i+1:]
	i = strings.Index(s, "\n```")
	if i < 0 {
		t.Fatal(heading)
	}
	s = s[:i]
	if newline {
		s += "\n"
	}
	return strings.ReplaceAll(s, "/scan", root)
}

func TestF010ExecutableExamples(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "license-checker")
	build := exec.Command("go", "build", "-o", bin, ".")
	if b, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, b)
	}
	scan := scanFixtureF009(t)
	run := func(cwd string, extraEnv []string, args ...string) (string, string, int) {
		t.Helper()
		cmd := exec.Command(bin, args...)
		cmd.Dir = cwd
		for _, e := range os.Environ() {
			k, _, _ := strings.Cut(e, "=")
			if k != "DEBUG" && !strings.HasPrefix(strings.ToUpper(k), "DEBUG_") && k != "FORCE_COLOR" && k != "NODE_DEBUG" {
				cmd.Env = append(cmd.Env, e)
			}
		}
		cmd.Env = append(cmd.Env, extraEnv...)
		var out, stderr bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &stderr
		err := cmd.Run()
		code := 0
		if err != nil {
			var ok bool
			var ex *exec.ExitError
			ex, ok = err.(*exec.ExitError)
			if !ok {
				t.Fatal(err)
			}
			code = ex.ExitCode()
		}
		return out.String(), stderr.String(), code
	}
	base := []string{"--start", scan, "--relativeLicensePath", "--no-color"}
	for _, tc := range []struct {
		name, heading string
		flags         []string
		lf, custom    bool
	}{
		{"json", "### JSON\n", []string{"--json"}, true, true},
		{"tree", "### Tree\n", nil, true, true},
		{"summary", "### Summary\n", []string{"--summary"}, true, true},
		{"csv", "### CSV custom\n", []string{"--csv"}, false, true},
		{"markdown", "### Markdown custom\n", []string{"--markdown"}, true, true},
		{"mixed", "### Mixed flags: complete collision output", []string{"--json", "--csv", "--markdown", "--summary"}, true, true},
		{"csv-default", "**Default CSV**,", []string{"--csv"}, false, false},
		{"markdown-default", "**Default Markdown**,", []string{"--markdown"}, true, false},
		{"csv-prefix", "**Default CSV with truthy prefix**", []string{"--csv", "--csvComponentPrefix", "local-audit"}, false, false},
		{"custom-prefix", "**Custom CSV with truthy prefix**", []string{"--csv", "--csvComponentPrefix", "local-audit"}, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{}, base...)
			if tc.custom {
				args = append(args, "--customPath", filepath.Join(scan, "format.json"))
			}
			args = append(args, tc.flags...)
			want := outputSpecF010(t, tc.heading, tc.lf, scan)
			out, stderr, code := run(scan, nil, args...)
			if code != 0 || stderr != "" || out != want+"\n" {
				t.Fatalf("status %d stderr %q\ngot %q\nwant %q", code, stderr, out, want+"\n")
			}
			dest := filepath.Join(t.TempDir(), "out", "report")
			args = append(args, "--out", dest)
			out, stderr, code = run(scan, nil, args...)
			got, err := os.ReadFile(dest)
			if code != 0 || stderr != "" || out != "" || err != nil || string(got) != want {
				t.Fatalf("status %d stderr %q stdout %q err %v\ngot %q\nwant %q", code, stderr, out, err, got, want)
			}
		})
	}
	args := append(append([]string{}, base...), "--customPath", filepath.Join(scan, "format.json"), "--json")
	exports := filepath.Join(t.TempDir(), "copies")
	reportPath := filepath.Join(exports, "report.json")
	out, stderr, code := run(scan, nil, append(append([]string{}, args...), "--files", exports, "--out", reportPath)...)
	warnings := "no license file found for: app@1.0.0\nno license file found for: beta@1.0.0\nno license file found for: deep@1.0.0\nno license file found for: devtool@1.0.0\nno license file found for: gamma@1.0.0\nno license file found for: letter@1.0.0\nno license file found for: mono@1.0.0\nno license file found for: shared@1.0.0\nno license file found for: spare@1.0.0\nno license file found for: theta@1.0.0\n"
	if code != 0 || out != "" || stderr != warnings {
		t.Fatalf("%d %q %q", code, out, stderr)
	}
	for name, want := range map[string]string{"alpha@1.0.0-LICENSE.txt": "Copyright (c) Alpha\n\nCopyright (c) Other\n\nLicense \"body\"\n", "kappa@1.0.0-LICENSE.txt": "Apache License\n\nAutomatic detection.\n", "local@1.0.0-LICENSE.txt": "Permission is hereby granted, free of charge, to any\n"} {
		got, err := os.ReadFile(filepath.Join(exports, name))
		if err != nil || string(got) != want {
			t.Fatal(name, string(got), err)
		}
	}
	if _, err := os.Stat(reportPath); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(exports)
	if err != nil || len(entries) != 3 {
		t.Fatal(entries, err)
	}
	t.Run("colored-summary", func(t *testing.T) {
		colored := strings.ReplaceAll(outputSpecF010(t, "### Colored `/scan` summary delivery", true, scan), "ESC", "\x1b")
		colorArgs := []string{"--start", scan, "--relativeLicensePath", "--customPath", filepath.Join(scan, "format.json"), "--summary", "--color"}
		out, stderr, code := run(scan, []string{"FORCE_COLOR=1"}, colorArgs...)
		if code != 0 || stderr != "" || out != colored+"\n" {
			t.Fatalf("%d %q got %q want %q", code, stderr, out, colored+"\n")
		}
		dest := filepath.Join(t.TempDir(), "summary")
		out, stderr, code = run(scan, []string{"FORCE_COLOR=1"}, append(colorArgs, "--out", dest)...)
		got, err := os.ReadFile(dest)
		if code != 0 || out != "" || stderr != "" || err != nil || string(got) != colored {
			t.Fatalf("%d %q %q %q %v", code, out, stderr, got, err)
		}
	})
	t.Run("sink-failures", func(t *testing.T) {
		tmp := t.TempDir()
		t.Run("name-too-long", func(t *testing.T) {
			parent := t.TempDir()
			longParent := filepath.Join(parent, strings.Repeat("a", 256))
			report := filepath.Join(longParent, "report.json")
			out, stderr, code := run(scan, nil, append(append([]string{}, args...), "--out", report)...)
			if code != 1 || out != "" || !strings.Contains(stderr, "ENAMETOOLONG") || !strings.Contains(stderr, "mkdir") || !strings.Contains(stderr, longParent) {
				t.Fatalf("status %d stdout %q stderr %q", code, out, stderr)
			}
			// Exact wording is restricted to the named Linux diagnostic profile.
			if runtime.GOOS == "linux" && runtime.GOARCH == "amd64" {
				want := "Error: ENAMETOOLONG: name too long, mkdir '" + longParent + "'\n"
				if stderr != want {
					t.Fatalf("got %q want %q", stderr, want)
				}
			}
			entries, err := os.ReadDir(parent)
			if err != nil || len(entries) != 0 {
				t.Fatalf("unexpected output %v: %v", entries, err)
			}
		})
		regular := filepath.Join(tmp, "regular")
		if err := os.WriteFile(regular, []byte("old"), 0600); err != nil {
			t.Fatal(err)
		}
		out, stderr, code := run(scan, nil, append(append([]string{}, args...), "--out", filepath.Join(regular, "report"))...)
		if code != 1 || out != "" || !strings.Contains(stderr, "EEXIST") || !strings.Contains(stderr, "mkdir") || !strings.Contains(stderr, regular) {
			t.Fatal(code, out, stderr)
		}
		dest := filepath.Join(tmp, "dir")
		if err := os.Mkdir(dest, 0700); err != nil {
			t.Fatal(err)
		}
		out, stderr, code = run(scan, nil, append(append([]string{}, args...), "--out", dest)...)
		if code != 1 || out != "" || !strings.Contains(stderr, "EISDIR") || !strings.Contains(stderr, "open") || !strings.Contains(stderr, dest) {
			t.Fatal(code, out, stderr)
		}
		target := filepath.Join(tmp, "copy")
		if err := os.MkdirAll(filepath.Join(target, "kappa@1.0.0-LICENSE.txt"), 0700); err != nil {
			t.Fatal(err)
		}
		out, stderr, code = run(scan, nil, append(append([]string{}, args...), "--files", target)...)
		prefix := strings.Join(strings.Split(warnings, "\n")[:5], "\n") + "\n"
		if code != 1 || out != "" || !strings.HasPrefix(stderr, prefix) || !strings.Contains(stderr, "EISDIR") || !strings.Contains(stderr, "open") {
			t.Fatal(code, out, stderr)
		}
		if b, err := os.ReadFile(filepath.Join(target, "alpha@1.0.0-LICENSE.txt")); err != nil || string(b) != "Copyright (c) Alpha\n\nCopyright (c) Other\n\nLicense \"body\"\n" {
			t.Fatal(string(b), err)
		}
		other := filepath.Join(tmp, "other")
		if err := os.MkdirAll(filepath.Join(other, "node_modules/alpha"), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(other, "node_modules/alpha/LICENSE"), []byte("alpha from cwd\n"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(other, "node_modules/kappa/README.md"), 0700); err != nil {
			t.Fatal(err)
		}
		readTarget := filepath.Join(tmp, "read-output")
		out, stderr, code = run(other, nil, append(append([]string{}, args...), "--files", readTarget)...)
		if code != 1 || out != "" || !strings.HasPrefix(stderr, prefix) || !strings.Contains(stderr, "EISDIR") || !strings.Contains(stderr, ", read") {
			t.Fatal(code, out, stderr)
		}
		if b, err := os.ReadFile(filepath.Join(readTarget, "alpha@1.0.0-LICENSE.txt")); err != nil || string(b) != "alpha from cwd\n" {
			t.Fatal(string(b), err)
		}
		if _, err := os.Stat(filepath.Join(readTarget, "local@1.0.0-LICENSE.txt")); !os.IsNotExist(err) {
			t.Fatal(err)
		}
		if os.Geteuid() != 0 {
			denied := filepath.Join(other, "node_modules/kappa/README.md")
			if err := os.Remove(denied); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(denied, []byte("denied"), 0000); err != nil {
				t.Fatal(err)
			}
			deniedTarget := filepath.Join(tmp, "denied-output")
			out, stderr, code = run(other, nil, append(append([]string{}, args...), "--files", deniedTarget)...)
			if code != 1 || out != "" || !strings.HasPrefix(stderr, prefix) || !strings.Contains(stderr, "EACCES") || !strings.Contains(stderr, "open") || !strings.Contains(stderr, "node_modules/kappa/README.md") {
				t.Fatal(code, out, stderr)
			}
			if b, err := os.ReadFile(filepath.Join(deniedTarget, "alpha@1.0.0-LICENSE.txt")); err != nil || string(b) != "alpha from cwd\n" {
				t.Fatal(string(b), err)
			}
			if _, err := os.Stat(filepath.Join(deniedTarget, "local@1.0.0-LICENSE.txt")); !os.IsNotExist(err) {
				t.Fatal(err)
			}
		} else {
			t.Log("permission-denied executable case skipped for root; injected EACCES covered by delivery tests")
		}
	})
	t.Run("synthetic-exit", func(t *testing.T) {
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, "package.json"), []byte("{\"name\":\"synthetic\",\"version\":\"1.0.0\",\"license\":\"MIT\"}\n"), 0600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(bin)
		cmd.Dir = root
		cmd.Stdout = io.Discard
		cmd.Stderr = io.Discard
		if err := cmd.Run(); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("empty-result", func(t *testing.T) {
		for _, name := range []string{"kappa", "local", "mono", "theta"} {
			path := filepath.Join(scan, "node_modules", name, "package.json")
			body := "{\"name\":\"" + name + "\",\"version\":\"1.0.0\",\"license\":\"MIT\"}\n"
			if err := os.WriteFile(path, []byte(body), 0600); err != nil {
				t.Fatal(err)
			}
		}
		emptyArgs := append(append([]string{}, args...), "--onlyunknown")
		out, stderr, code := run(scan, nil, emptyArgs...)
		wantErr := "Found error\nError: No packages found in this path..\n"
		if code != 0 || out != "{}\n\n" || stderr != wantErr {
			t.Fatal(code, out, stderr)
		}
		dest := filepath.Join(t.TempDir(), "empty.json")
		out, stderr, code = run(scan, nil, append(emptyArgs, "--out", dest)...)
		got, err := os.ReadFile(dest)
		if code != 0 || out != "" || stderr != wantErr || err != nil || string(got) != "{}\n" {
			t.Fatal(code, out, stderr, string(got), err)
		}
	})
}
