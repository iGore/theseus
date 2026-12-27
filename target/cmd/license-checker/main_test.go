package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"theseus/license-checker/internal/jsvalue"
)

func TestExecutableF006Examples(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "license-checker")
	build := exec.Command("go", "build", "-o", bin, "./cmd/license-checker")
	build.Dir = "../.."
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, output)
	}
	run := func(cwd string, args ...string) (string, string, int) {
		t.Helper()
		c := exec.Command(bin, args...)
		c.Dir = cwd
		c.Env = []string{"PATH=" + os.Getenv("PATH"), "FORCE_COLOR=0"}
		var out, stderr bytes.Buffer
		c.Stdout = &out
		c.Stderr = &stderr
		err := c.Run()
		status := 0
		if err != nil {
			if exit, ok := err.(*exec.ExitError); ok {
				status = exit.ExitCode()
			} else {
				t.Fatal(err)
			}
		}
		return out.String(), stderr.String(), status
	}
	out, stderr, status := run(dir, "--help")
	if out != "" || stderr != helpText || status != 0 {
		t.Fatal(out, stderr, status)
	}
	for _, tc := range []struct{ name, manifest, format, contains string }{
		{"null-format", "", "null\n", "TypeError: Cannot read properties of null (reading 'repository')"},
		{"null-license", `{"name":"app","version":"1.0.0","description":"Root application","licenses":[null]}`, "", "TypeError: Cannot read properties of null (reading 'type')"},
		{"number-readme", `{"name":"app","version":"1.0.0","description":"Root application","readme":42,"license":"MIT"}`, "", "TypeError: json.readme.toLowerCase is not a function"},
		{"number-license", `{"name":"app","version":"1.0.0","description":"Root application","license":{"type":42}}`, "", "TypeError: str.replace is not a function"},
		{"file-path", `{"name":"app","version":"1.0.0","description":"Root application","readme":"ordinary readme","license":"MIT","path":"FORMAT_PATH"}`, "", "ENOTDIR"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			scan := filepath.Join(dir, tc.name)
			createRealisticFixture(t, scan)
			formatPath := filepath.Join(scan, "format.json")
			if tc.format != "" {
				if err := os.WriteFile(formatPath, []byte(tc.format), 0644); err != nil {
					t.Fatal(err)
				}
			}
			if tc.manifest != "" {
				manifest := strings.ReplaceAll(tc.manifest, "FORMAT_PATH", formatPath)
				if err := os.WriteFile(filepath.Join(scan, "package.json"), []byte(manifest+"\n"), 0644); err != nil {
					t.Fatal(err)
				}
			}
			out, stderr, status := run(scan, "--start", scan, "--json", "--no-color", "--customPath", formatPath)
			if status != 1 || out != "" || !strings.Contains(stderr, tc.contains) {
				t.Fatalf("status %d stdout %q stderr %q", status, out, stderr)
			}
			if tc.name == "null-format" && stderr != tc.contains+"\n" {
				t.Fatalf("null-format stderr %q", stderr)
			}
		})
	}
	t.Run("unreadable-license", func(t *testing.T) {
		scan := filepath.Join(dir, "unreadable-license")
		if err := os.MkdirAll(scan, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(scan, "package.json"), []byte(`{"name":"locale","version":"0.1.0","license":"https://license.example/terms"}`+"\n"), 0644); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(scan, "LICENSE")
		if err := os.WriteFile(path, []byte("Permission is hereby granted, free of charge, to any\n"), 0000); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(path, 0600) })
		f, err := os.Open(path)
		if err == nil {
			_ = f.Close()
			t.Skip("effective privileges bypass mode 000")
		}
		if !errors.Is(err, syscall.EACCES) {
			t.Fatalf("precondition: %v", err)
		}
		out, stderr, status := run(scan, "--start", scan, "--json", "--no-color")
		if status != 1 || out != "" || !strings.Contains(stderr, "EACCES") || !strings.Contains(stderr, "open") || !strings.Contains(stderr, path) || strings.Contains(stderr, "Found error") {
			t.Fatalf("status %d stdout %q stderr %q", status, out, stderr)
		}
	})
	t.Run("unreadable-directory", func(t *testing.T) {
		scan := filepath.Join(dir, "unreadable-directory")
		locked := filepath.Join(scan, "locked")
		if err := os.MkdirAll(locked, 0700); err != nil {
			t.Fatal(err)
		}
		manifest := fmt.Sprintf(`{"name":"p","version":"1.0.0","description":"Root application","readme":"ordinary readme","license":"MIT","path":%q}`+"\n", locked)
		if err := os.WriteFile(filepath.Join(scan, "package.json"), []byte(manifest), 0644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(locked, 0000); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(locked, 0700) })
		f, err := os.Open(locked)
		if err == nil {
			_ = f.Close()
			t.Skip("effective privileges bypass mode 000")
		}
		if !errors.Is(err, syscall.EACCES) {
			t.Fatalf("precondition: %v", err)
		}
		out, stderr, status := run(scan, "--start", scan, "--json", "--no-color")
		if status != 1 || out != "" || !strings.Contains(stderr, "EACCES") || !strings.Contains(stderr, "scandir") || !strings.Contains(stderr, locked) || strings.Contains(stderr, "Found error") {
			t.Fatalf("status %d stdout %q stderr %q", status, out, stderr)
		}
	})
}

func TestF005ExecutableExamples(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "license-checker")
	build := exec.Command("go", "build", "-o", binary, "./cmd/license-checker")
	build.Dir = "../.."
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, output)
	}
	root := filepath.Join(dir, "scan")
	if err := os.Mkdir(root, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "package.json"), []byte("null\n"), 0600); err != nil {
		t.Fatal(err)
	}
	empty := filepath.Join(dir, "empty")
	if err := os.Mkdir(empty, 0755); err != nil {
		t.Fatal(err)
	}
	dangling := filepath.Join(dir, "dangling")
	if err := os.Symlink(filepath.Join(dir, "missing"), dangling); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path           string
		stdout, stderr string
		status         int
	}{
		{filepath.Join(dir, "missing"), "{}\n\n", "Found error\nError: No packages found in this path..\n", 0},
		{dangling, "{}\n\n", "Found error\nError: No packages found in this path..\n", 0},
		{empty, "{}\n\n", "Found error\nError: No packages found in this path..\n", 0},
		{root, "", "TypeError: Cannot read properties of null (reading 'bundledDependencies')\n", 1},
	} {
		cmd := exec.Command(binary, "--start", tc.path, "--json", "--no-color")
		cmd.Env = append(os.Environ(), "DEBUG=", "DEBUG_NOPT=", "NOPT_DEBUG=")
		var out, errout bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &errout
		err := cmd.Run()
		status := 0
		if err != nil {
			if e, ok := err.(*exec.ExitError); ok {
				status = e.ExitCode()
			} else {
				t.Fatal(err)
			}
		}
		if status != tc.status || out.String() != tc.stdout || errout.String() != tc.stderr {
			t.Errorf("%s: %d %q %q", tc.path, status, out.String(), errout.String())
		}
	}

	// Repeat the specified mutations against the complete on-disk /scan fixture
	// from a separate existing working directory.
	realistic := filepath.Join(dir, "realistic-scan")
	createRealisticFixture(t, realistic)
	checkRealistic := func(wantOut, wantErr string, wantStatus int) {
		t.Helper()
		cmd := exec.Command(binary, "--start", realistic, "--json", "--no-color")
		cmd.Dir = dir
		cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "FORCE_COLOR=0"}
		var out, errout bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &errout
		err := cmd.Run()
		status := 0
		if err != nil {
			exit, ok := err.(*exec.ExitError)
			if !ok {
				t.Fatal(err)
			}
			status = exit.ExitCode()
		}
		if status != wantStatus || out.String() != wantOut || errout.String() != wantErr {
			t.Fatalf("realistic fixture: status=%d stdout=%q stderr=%q", status, out.String(), errout.String())
		}
	}
	if err := os.RemoveAll(realistic); err != nil {
		t.Fatal(err)
	}
	checkRealistic("{}\n\n", "Found error\nError: No packages found in this path..\n", 0)
	createRealisticFixture(t, realistic)
	if err := os.WriteFile(filepath.Join(realistic, "package.json"), []byte("null\n"), 0600); err != nil {
		t.Fatal(err)
	}
	checkRealistic("", "TypeError: Cannot read properties of null (reading 'bundledDependencies')\n", 1)

	projectedParent := filepath.Join(dir, "projected-fixture")
	scan := createProjectedRootFixture(t, projectedParent)
	cmd := exec.Command(binary, "--start", scan, "--json", "--no-color", "--relativeLicensePath")
	cmd.Dir = dir
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "FORCE_COLOR=0"}
	var out, errout bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errout
	if err := cmd.Run(); err != nil {
		t.Fatalf("projected fixture: %v stdout=%q stderr=%q", err, out.String(), errout.String())
	}
	if errout.String() != "" {
		t.Fatalf("projected fixture stderr=%q", errout.String())
	}
	assertProjectedLicenseJSON(t, out.String())
}

func TestF005RealisticMutations(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "license-checker")
	build := exec.Command("go", "build", "-o", binary, "./cmd/license-checker")
	build.Dir = "../.."
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, output)
	}
	root := filepath.Join(dir, "scan")
	createRealisticFixture(t, root)
	if err := os.RemoveAll(root); err != nil {
		t.Fatal(err)
	}
	check := func(wantOut, wantErr string, wantStatus int) {
		t.Helper()
		cmd := exec.Command(binary, "--start", root, "--json", "--no-color")
		cmd.Dir = dir
		cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "FORCE_COLOR=0"}
		var out, errout bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &errout
		err := cmd.Run()
		status := 0
		if err != nil {
			if exit, ok := err.(*exec.ExitError); ok {
				status = exit.ExitCode()
			} else {
				t.Fatal(err)
			}
		}
		if status != wantStatus || out.String() != wantOut || errout.String() != wantErr {
			t.Fatalf("%d %q %q", status, out.String(), errout.String())
		}
	}
	check("{}\n\n", "Found error\nError: No packages found in this path..\n", 0)
	if err := os.Mkdir(root, 0755); err != nil {
		t.Fatal(err)
	}
	check("{}\n\n", "Found error\nError: No packages found in this path..\n", 0)
	if err := os.Remove(root); err != nil {
		t.Fatal(err)
	}
	createRealisticFixture(t, root)
	if err := os.WriteFile(filepath.Join(root, "package.json"), []byte("null\n"), 0600); err != nil {
		t.Fatal(err)
	}
	check("", "TypeError: Cannot read properties of null (reading 'bundledDependencies')\n", 1)
}

func TestModule(t *testing.T) {
	c := exec.Command("go", "list", "-m")
	c.Dir = "../.."
	b, e := c.Output()
	if e != nil || string(b) != "theseus/license-checker\n" {
		t.Fatalf("%q %v", b, e)
	}
}

const expectedHelp = "license-checker@25.0.1\n\n   --production only show production dependencies.\n   --development only show development dependencies.\n   --unknown report guessed licenses as unknown licenses.\n   --start [path of the initial json to look for]\n   --onlyunknown only list packages with unknown or guessed licenses.\n   --json output in json format.\n   --csv output in csv format.\n   --csvComponentPrefix column prefix for components in csv file\n   --out [filepath] write the data to a specific file.\n   --customPath to add a custom Format file in JSON\n   --exclude [list] exclude modules which licenses are in the comma-separated list from the output\n   --relativeLicensePath output the location of the license files as relative paths\n   --summary output a summary of the license usage\n   --failOn [list] fail (exit with code 1) on the first occurrence of the licenses of the semicolon-separated list\n   --onlyAllow [list] fail (exit with code 1) on the first occurrence of the licenses not in the semicolon-seperated list\n   --direct look for direct dependencies only\n   --packages [list] restrict output to the packages (package@version) in the semicolon-seperated list\n   --excludePackages [list] restrict output to the packages (package@version) not in the semicolon-seperated list\n   --excludePrivatePackages restrict output to not include any package marked as private\n\n   --version The current version\n   --help  The text you are reading right now :)\n \n\n"

func TestHelpText(t *testing.T) {
	if helpText != expectedHelp {
		t.Fatalf("help bytes mismatch: %q", helpText)
	}
}
func TestLiteralEarlyFlags(t *testing.T) {
	for _, tc := range []struct {
		args []string
		h, v bool
	}{{[]string{"--start", "/scan", "--help"}, true, false}, {[]string{"ignored", "-h"}, true, false}, {[]string{"--version"}, false, true}, {[]string{"-v"}, false, true}, {[]string{"--help", "--version"}, true, true}, {[]string{"-v", "-h"}, true, true}, {nil, false, false}} {
		h, v := literalEarlyFlags(tc.args)
		if h != tc.h || v != tc.v {
			t.Errorf("%v: %v %v", tc.args, h, v)
		}
	}
}
func TestVersionText(t *testing.T) {
	if versionText != "25.0.1\n" {
		t.Fatalf("%q", versionText)
	}
}
func TestEarlyExit(t *testing.T) {
	for _, tc := range []struct {
		h, v, handled bool
		status        int
		text          string
	}{{true, true, true, 0, expectedHelp}, {true, false, true, 0, expectedHelp}, {false, true, true, 1, "25.0.1\n"}, {false, false, false, 0, ""}} {
		var b bytes.Buffer
		h, s := earlyExit(tc.h, tc.v, &b)
		if h != tc.handled || s != tc.status || b.String() != tc.text {
			t.Errorf("%+v: %v %d %q", tc, h, s, b.String())
		}
	}
}
func TestRun(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"fixture","version":"1.0.0","license":"MIT","dependencies":{}}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "node_modules"), 0755); err != nil {
		t.Fatal(err)
	}
	previous, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(previous); err != nil {
			t.Error(err)
		}
	})
	dir, err = os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "report")
	for _, tc := range []struct {
		args           []string
		status         int
		stdout, stderr string
	}{
		{[]string{"--help", "--version", "--failOn", "MIT", "--onlyAllow", "ISC"}, 0, "", expectedHelp},
		{[]string{"--version", "--failOn", "MIT", "--onlyAllow", "ISC"}, 1, "", "25.0.1\n"},
		{nil, 0, "└─ fixture@1.0.0\n   ├─ licenses: MIT\n   └─ path: " + dir + "\n\n", ""},
		{[]string{"--out", path, "--help"}, 0, "", expectedHelp},
	} {
		var out, errout bytes.Buffer
		status := run(tc.args, &out, &errout)
		if status != tc.status || out.String() != tc.stdout || errout.String() != tc.stderr {
			t.Errorf("%v: %d %q %q", tc.args, status, out.String(), errout.String())
		}
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("output file exists: %v", err)
	}
}

func TestRunStartAndEarlyVersion(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "node_modules", "child", "package.json")
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"fixture","version":"1.0.0","license":"MIT"}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(`{"name":"child","version":"1.0.0","license":"ISC"}`), 0644); err != nil {
		t.Fatal(err)
	}
	var out, errout bytes.Buffer
	if status := run([]string{"--version", "--start", "/missing"}, &out, &errout); status != 1 || out.Len() != 0 || errout.String() != "25.0.1\n" {
		t.Fatalf("%d %q %q", status, out.String(), errout.String())
	}
	out.Reset()
	errout.Reset()
	want := "├─ child@1.0.0\n│  ├─ licenses: ISC\n│  └─ path: " + filepath.Join(dir, "node_modules/child") + "\n└─ fixture@1.0.0\n   ├─ licenses: MIT\n   └─ path: " + dir + "\n\n"
	if status := run([]string{"--start", dir}, &out, &errout); status != 0 || out.String() != want || errout.Len() != 0 {
		t.Fatalf("%d %q %q", status, out.String(), errout.String())
	}
}

func createRealisticFixture(t *testing.T, scan string) {
	t.Helper()
	files := []struct{ path, body string }{
		{"package.json", "{\"name\":\"app\",\"version\":\"1.0.0\",\"description\":\"Root application\",\"license\":\"MIT\",\"dependencies\":{\"alpha\":\"1.0.0\",\"beta\":\"1.0.0\",\"gamma\":\"1.0.0\",\"kappa\":\"1.0.0\",\"letter\":\"1.0.0\",\"local\":\"1.0.0\",\"mono\":\"1.0.0\",\"theta\":\"1.0.0\",\"unmet\":\"1.0.0\"},\"devDependencies\":{\"devtool\":\"1.0.0\"},\"optionalDependencies\":{\"ghost\":\"1.0.0\"}}\n"},
		{"format.json", "{\"description\":\"n/a\",\"audit\":\"unset\",\"licenseModified\":\"no\",\"publisher\":false}\n"},
		{"node_modules/alpha/package.json", "{\"name\":\"alpha\",\"version\":\"1.0.0\",\"repository\":{\"type\":\"git\",\"url\":\"https://code.example/alpha.git\"},\"url\":{\"web\":\"https://web.example/alpha\"},\"author\":\"A. Dev <a@example.org> (https://author.example)\",\"license\":\"MIT OR ISC\",\"licenses\":[\"BSD-3-Clause\"],\"audit\":\"checked\",\"dependencies\":{\"alpha\":\"*\",\"deep\":\"1.0.0\",\"shared\":\"1.0.0\"}}\n"},
		{"node_modules/alpha/LICENSE", "Copyright (c) Alpha\n\nCopyright (c) Other\n\nLicense \"body\"\n"},
		{"node_modules/alpha/NOTICE.txt", "Alpha notices\n"},
		{"node_modules/alpha/node_modules/deep/package.json", "{\"name\":\"deep\",\"version\":\"1.0.0\",\"license\":{\"name\":\"BSD-3-Clause\"}}\n"},
		{"node_modules/beta/package.json", "{\"name\":\"beta\",\"version\":\"1.0.0\",\"url\":{\"web\":\"https://beta.example\"},\"licenses\":[{\"type\":\"BSD-3-Clause\",\"url\":\"https://ignored.example\"},{\"name\":\"Public Domain\"},\"MIT\"]}\n"},
		{"node_modules/devtool/package.json", "{\"name\":\"devtool\",\"version\":\"1.0.0\",\"licenses\":[{\"type\":\"ISC\"}],\"audit\":9}\n"},
		{"node_modules/gamma/package.json", "{\"name\":\"gamma\",\"version\":\"1.0.0\",\"private\":true,\"license\":\"Apache-2.0\"}\n"},
		{"node_modules/kappa/package.json", "{\"name\":\"kappa\",\"version\":\"1.0.0\"}\n"},
		{"node_modules/kappa/README.md", "Apache License\n\nAutomatic detection.\n"},
		{"node_modules/letter/package.json", "{\"name\":\"letter\",\"version\":\"1.0.0\",\"license\":\"See license in MY-LICENSE.md\"}\n"},
		{"node_modules/local/package.json", "{\"name\":\"local\",\"version\":\"1.0.0\",\"license\":\"https://license.example/terms\"}\n"},
		{"node_modules/local/LICENSE", "Permission is hereby granted, free of charge, to any\n"},
		{"node_modules/mono/package.json", "{\"name\":\"mono\",\"version\":\"1.0.0\",\"license\":\"unrecognized terms\"}\n"},
		{"node_modules/shared/package.json", "{\"name\":\"shared\",\"version\":\"1.0.0\",\"license\":{\"type\":\"ISC\"}}\n"},
		{"node_modules/spare/package.json", "{\"name\":\"spare\",\"version\":\"1.0.0\",\"license\":\"Public Domain\"}\n"},
		{"node_modules/theta/package.json", "{\"name\":\"theta\",\"version\":\"1.0.0\",\"license\":\"unknown declaration\"}\n"},
		{"node_modules/theta/COPYING", "The ISC License\n"},
	}
	for _, file := range files {
		p := filepath.Join(scan, filepath.FromSlash(file.path))
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(file.body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(scan, "node_modules/theta/LICENSE"), 0755); err != nil {
		t.Fatal(err)
	}
}

func TestExecutableEarlyExits(t *testing.T) {
	root := t.TempDir()
	scan := filepath.Join(root, "scan")
	bin := filepath.Join(root, "license-checker")
	createRealisticFixture(t, scan)
	build := exec.Command("go", "build", "-o", bin, "./cmd/license-checker")
	build.Dir = "../.."
	if b, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %s %v", b, err)
	}
	for _, tc := range []struct {
		args   []string
		status int
		text   string
	}{{[]string{"--start", scan, "--help"}, 0, expectedHelp}, {[]string{"--start", scan, "--version"}, 1, "25.0.1\n"}, {[]string{"-h"}, 0, expectedHelp}, {[]string{"-v"}, 1, "25.0.1\n"}, {[]string{"ignored", "--help"}, 0, expectedHelp}, {[]string{"--help", "--version", "--failOn", "MIT", "--onlyAllow", "ISC"}, 0, expectedHelp}} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			c := exec.Command(bin, tc.args...)
			var out, errout bytes.Buffer
			c.Stdout = &out
			c.Stderr = &errout
			err := c.Run()
			status := 0
			if err != nil {
				if e, ok := err.(*exec.ExitError); ok {
					status = e.ExitCode()
				} else {
					t.Fatal(err)
				}
			}
			if status != tc.status || out.Len() != 0 || errout.String() != tc.text {
				t.Errorf("status %d stdout %q stderr %q", status, out.String(), errout.String())
			}
		})
	}
}

func TestMainWiring(t *testing.T) {
	root := t.TempDir()
	bin := filepath.Join(root, "license-checker")
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/license-checker")
	cmd.Dir = "../.."
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build: %s %v", out, err)
	}
	dir := filepath.Join(root, "fixture")
	if err := os.MkdirAll(filepath.Join(dir, "node_modules"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"fixture","version":"1.0.0","license":"MIT","dependencies":{}}`), 0644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args   []string
		status int
		stderr string
	}{{[]string{"--version"}, 1, "25.0.1\n"}, {nil, 0, ""}} {
		c := exec.Command(bin, tc.args...)
		c.Dir = dir
		var out, errout bytes.Buffer
		c.Stdout = &out
		c.Stderr = &errout
		err := c.Run()
		status := 0
		if err != nil {
			if e, ok := err.(*exec.ExitError); ok {
				status = e.ExitCode()
			} else {
				t.Fatal(err)
			}
		}
		if status != tc.status || errout.String() != tc.stderr || (len(tc.args) > 0 && out.Len() != 0) {
			t.Fatalf("%v: status %d stdout %q stderr %q", tc.args, status, out.String(), errout.String())
		}
	}
	childPath := filepath.Join(dir, "node_modules", "child", "package.json")
	if err := os.MkdirAll(filepath.Dir(childPath), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(childPath, []byte(`{"name":"child","version":"1.0.0","license":"ISC"}`), 0644); err != nil {
		t.Fatal(err)
	}
	c := exec.Command(bin)
	c.Dir = dir
	var out, errout bytes.Buffer
	c.Stdout = &out
	c.Stderr = &errout
	err := c.Run()
	want := "├─ child@1.0.0\n│  ├─ licenses: ISC\n│  └─ path: " + filepath.Join(dir, "node_modules", "child") + "\n└─ fixture@1.0.0\n   ├─ licenses: MIT\n   └─ path: " + dir + "\n\n"
	if err != nil || out.String() != want || errout.Len() != 0 {
		t.Fatalf("main scan: %v %q %q", err, out.String(), errout.String())
	}
}

func TestExecutableInvocation(t *testing.T) {
	root := t.TempDir()
	bin := filepath.Join(root, "license-checker")
	build := exec.Command("go", "build", "-o", bin, "./cmd/license-checker")
	build.Dir = "../.."
	if b, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %s %v", b, err)
	}
	dir := filepath.Join(root, "fixture")
	if err := os.MkdirAll(filepath.Join(dir, "node_modules"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"fixture","version":"1.0.0","license":"MIT","dependencies":{}}`), 0644); err != nil {
		t.Fatal(err)
	}
	c := exec.Command(bin)
	c.Dir = dir
	var out, errout bytes.Buffer
	c.Stdout = &out
	c.Stderr = &errout
	err := c.Run()
	want := "└─ fixture@1.0.0\n   ├─ licenses: MIT\n   └─ path: " + dir + "\n\n"
	if err != nil || out.String() != want || errout.Len() != 0 {
		t.Fatalf("exit %v stdout %q stderr %q", err, out.String(), errout.String())
	}
	scan := filepath.Join(root, "scan")
	createRealisticFixture(t, scan)
	c = exec.Command(bin)
	c.Dir = scan
	out.Reset()
	errout.Reset()
	c.Stdout = &out
	c.Stderr = &errout
	if err = c.Run(); err != nil || errout.Len() != 0 {
		t.Fatalf("realistic scan: %v stdout %q stderr %q", err, out.String(), errout.String())
	}
	expectedTree := strings.ReplaceAll(realisticTree, "<scan>", scan)
	if out.String() != expectedTree {
		t.Errorf("realistic tree mismatch\ngot: %q\nwant: %q", out.String(), expectedTree)
	}
	ids := []string{"alpha@1.0.0", "app@1.0.0", "beta@1.0.0", "deep@1.0.0", "devtool@1.0.0", "gamma@1.0.0", "kappa@1.0.0", "letter@1.0.0", "local@1.0.0", "mono@1.0.0", "shared@1.0.0", "spare@1.0.0", "theta@1.0.0"}
	last := -1
	for _, id := range ids {
		if strings.Count(out.String(), id) != 1 {
			t.Fatalf("ID %s not unique: %q", id, out.String())
		}
		pos := strings.Index(out.String(), id)
		if pos <= last {
			t.Fatalf("ID order %s: %q", id, out.String())
		}
		last = pos
	}
	for _, tc := range []struct{ id, license string }{{"gamma@1.0.0", "UNLICENSED"}, {"theta@1.0.0", "ISC*"}} {
		start := strings.Index(out.String(), tc.id)
		section := out.String()[start:]
		if end := strings.Index(section, "\n├─ "); end >= 0 {
			section = section[:end]
		}
		if end := strings.Index(section, "\n└─ "); end >= 0 {
			section = section[:end]
		}
		if !strings.Contains(section, "licenses: "+tc.license) {
			t.Fatalf("%s missing license %s: %q", tc.id, tc.license, section)
		}
	}

}

const realisticTree = "├─ alpha@1.0.0\n│  ├─ licenses: MIT OR ISC\n│  ├─ repository: https://code.example/alpha\n│  ├─ url: https://author.example\n│  ├─ publisher: A. Dev\n│  ├─ email: a@example.org\n│  ├─ path: <scan>/node_modules/alpha\n│  ├─ licenseFile: <scan>/node_modules/alpha/LICENSE\n│  └─ noticeFile: <scan>/node_modules/alpha/NOTICE.txt\n├─ app@1.0.0\n│  ├─ licenses: MIT\n│  └─ path: <scan>\n├─ beta@1.0.0\n│  ├─ licenses\n│  │  ├─ 0: BSD-3-Clause\n│  │  ├─ 1: Public Domain\n│  │  └─ 2: MIT\n│  ├─ url: https://beta.example\n│  └─ path: <scan>/node_modules/beta\n├─ deep@1.0.0\n│  ├─ licenses: BSD-3-Clause\n│  └─ path: <scan>/node_modules/alpha/node_modules/deep\n├─ devtool@1.0.0\n│  ├─ licenses: ISC\n│  └─ path: <scan>/node_modules/devtool\n├─ gamma@1.0.0\n│  ├─ licenses: UNLICENSED\n│  ├─ private: true\n│  └─ path: <scan>/node_modules/gamma\n├─ kappa@1.0.0\n│  ├─ licenses: Apache*\n│  ├─ path: <scan>/node_modules/kappa\n│  └─ licenseFile: <scan>/node_modules/kappa/README.md\n├─ letter@1.0.0\n│  ├─ licenses: Custom: MY-LICENSE.md\n│  └─ path: <scan>/node_modules/letter\n├─ local@1.0.0\n│  ├─ licenses: MIT*\n│  ├─ path: <scan>/node_modules/local\n│  └─ licenseFile: <scan>/node_modules/local/LICENSE\n├─ mono@1.0.0\n│  ├─ licenses: UNKNOWN\n│  └─ path: <scan>/node_modules/mono\n├─ shared@1.0.0\n│  ├─ licenses: ISC\n│  └─ path: <scan>/node_modules/shared\n├─ spare@1.0.0\n│  ├─ licenses: Public Domain\n│  └─ path: <scan>/node_modules/spare\n└─ theta@1.0.0\n   ├─ licenses: ISC*\n   └─ path: <scan>/node_modules/theta\n\n"

func TestLicenseStagesBinding(t *testing.T) {
	s := newLicenseStages()
	for _, c := range []struct{ in, out string }{{"MIT OR ISC", "MIT OR ISC"}, {"The ISC License MIT", "ISC*"}} {
		v, err := s.Classifier.Classify(jsvalue.NewValue(c.in))
		if err != nil || v.Data != c.out {
			t.Fatal(v, err)
		}
	}
	for _, c := range []struct{ in, out []string }{{[]string{"COPYING", "LICENSE"}, []string{"LICENSE", "COPYING"}}, {[]string{"COPYING", "LICENCE.txt", "LICENSE-MIT", "LICENSE", "README.md", "license-other.txt", "LICENCE-APACHE", "unrelated"}, []string{"LICENSE", "LICENSE-MIT", "LICENCE.txt", "LICENCE-APACHE", "COPYING", "README.md"}}} {
		if got := s.Candidates.Select(c.in); !reflect.DeepEqual(got, c.out) {
			t.Fatal(got)
		}
	}
}
func TestLicenseStageConstruction(t *testing.T) {
	count := 0
	factory := func() licenseStages { count++; return newLicenseStages() }
	var out, errout bytes.Buffer
	runWithStages([]string{"--help"}, &out, &errout, factory)
	runWithStages([]string{"--version"}, &out, &errout, factory)
	if count != 0 {
		t.Fatal(count)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"example","version":"1.0.0","license":"MIT"}`), 0600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errout.Reset()
	if status := runWithStages([]string{"--start", dir, "--json"}, &out, &errout, factory); status != 0 {
		t.Fatalf("status %d: %s", status, errout.String())
	}
	if count != 1 {
		t.Fatal(count)
	}
}

func TestF007ExecutableExamples(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "license-checker")
	build := exec.Command("go", "build", "-o", bin, ".")
	if b, e := build.CombinedOutput(); e != nil {
		t.Fatalf("build: %s %v", b, e)
	}
	scan := f006Fixture(t)
	empty := t.TempDir()
	run := func(dir string, args ...string) (string, string, int) {
		t.Helper()
		cmd := exec.Command(bin, append([]string{"--start", dir, "--json", "--no-color"}, args...)...)
		cmd.Env = append(os.Environ(), "DEBUG=", "FORCE_COLOR=0")
		var out, errout bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &errout
		e := cmd.Run()
		code := 0
		if e != nil {
			if x, ok := e.(*exec.ExitError); ok {
				code = x.ExitCode()
			} else {
				t.Fatal(e)
			}
		}
		return out.String(), errout.String(), code
	}
	assert := func(dir string, args []string, wout, werr string, code int) {
		t.Helper()
		o, e, c := run(dir, args...)
		if o != wout || e != werr || c != code {
			t.Errorf("%v: stdout %q stderr %q exit %d; want %q %q %d", args, o, e, c, wout, werr, code)
		}
	}
	base := []string{"--relativeLicensePath", "--customPath", filepath.Join(scan, "format.json")}
	assert(empty, nil, "{}\n\n", "Found error\nError: No packages found in this path..\n", 0)
	assert(empty, []string{"--exclude", "MIT,\ufeff,BSD"}, "", "Error: Invalid argument. Expected non-empty string.\n", 1)
	assert(empty, []string{"--exclude", "MIT,\u0085,BSD"}, "{}\n\n", "Found error\nError: No packages found in this path..\n", 0)
	assert(scan, append(append([]string{}, base...), "--onlyunknown", "--packages", "missing@1.0.0"), "{}\n\n", "", 0)
	assert(scan, append(append([]string{}, base...), "--exclude", ","), "", "TypeError: Cannot read properties of null (reading 'map')\n", 1)
	assert(scan, append(append([]string{}, base...), "--exclude", "MIT, ,BSD"), "", "Error: Invalid argument. Expected non-empty string.\n", 1)
	assert(scan, append(append([]string{}, base...), "--exclude", "Public Domain"), "", "TypeError: Cannot read properties of null (reading 'type')\n", 1)
	beta := filepath.Join(scan, "node_modules/beta/package.json")
	if err := os.WriteFile(beta, []byte("{\"name\":\"beta\",\"version\":\"1.0.0\",\"url\":{\"web\":\"https://beta.example\"},\"licenses\":[\"ISC\",42]}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	assert(scan, append(append([]string{}, base...), "--exclude", "MIT"), "", "TypeError: Cannot read properties of undefined (reading 'indexOf')\n", 1)
	for _, name := range []string{"kappa", "local", "mono", "theta"} {
		p := filepath.Join(scan, "node_modules", name, "package.json")
		if err := os.WriteFile(p, []byte(fmt.Sprintf("{\"name\":%q,\"version\":\"1.0.0\",\"license\":\"MIT\"}\n", name)), 0644); err != nil {
			t.Fatal(err)
		}
	}
	assert(scan, append(append([]string{}, base...), "--onlyunknown"), "{}\n\n", "Found error\nError: No packages found in this path..\n", 0)
}

func TestF008PolicyWiring(t *testing.T) {
	var out, stderr bytes.Buffer
	count := 0
	factory := func() licenseStages { count++; return newLicenseStages() }
	if code := runWithStages([]string{"--failOn", "MIT", "--onlyAllow", "ISC"}, &out, &stderr, factory); code != 1 || out.String() != "" || stderr.String() != "--failOn and --onlyAllow can not be used at the same time. Choose one or the other.\n" || count != 0 {
		t.Fatal(code, out.String(), stderr.String(), count)
	}
	out.Reset()
	stderr.Reset()
	if code := runWithStages([]string{"--help", "--failOn", "MIT", "--onlyAllow", "ISC"}, &out, &stderr, factory); code != 0 || out.String() != "" || stderr.String() != helpText || count != 0 {
		t.Fatal(code, out.String(), stderr.String(), count)
	}
	dir := t.TempDir()
	if e := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"a","version":"1.0.0","license":"MIT"}`), 0600); e != nil {
		t.Fatal(e)
	}
	opts := jsvalue.NewObject()
	opts.Set("start", jsvalue.NewValue(dir))
	opts.Set("json", jsvalue.NewValue(true))
	opts.Set("failOn", jsvalue.NewValue(42))
	out.Reset()
	stderr.Reset()
	if code := runNormalWithStages(opts, &out, &stderr, factory); code != 1 || out.String() != "" || stderr.String() != "TypeError: checker.split is not a function\n" || count != 0 {
		t.Fatal(code, out.String(), stderr.String(), count)
	}
	opts.Set("onlyAllow", jsvalue.NewValue("ISC"))
	opts.Set("failOn", jsvalue.NewValue(" ; "))
	out.Reset()
	stderr.Reset()
	if code := runNormalWithStages(opts, &out, &stderr, factory); code != 0 || stderr.String() != "" || !strings.Contains(out.String(), `"licenses": "MIT"`) {
		t.Fatal(code, out.String(), stderr.String())
	}
	opts.Set("failOn", jsvalue.NewValue("MIT"))
	out.Reset()
	stderr.Reset()
	if code := runNormalWithStages(opts, &out, &stderr, factory); code != 1 || out.String() != "" || stderr.String() != "Found license defined by the --failOn flag: \"MIT\". Exiting.\n" {
		t.Fatal(code, out.String(), stderr.String())
	}
}
