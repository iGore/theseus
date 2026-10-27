package integration

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExecutableGrammarAndModePriority(t *testing.T) {
	bin := buildCLI(t)
	root, m := loadFixtureManifest(t)
	var c fixtureCase
	for _, v := range m.Cases {
		if v.ID == "I-all" {
			c = v
		}
	}
	scanRoot := fixturePath(t, root, c.InstalledTree)
	for _, tt := range []struct {
		name, mode string
		flags      []string
	}{
		{"zero-arguments", "tree", nil},
		{"ignored-positionals", "tree", []string{"scan", "somewhere"}},
		{"terminator", "tree", []string{"--", "--help", "--version"}},
		{"false-early", "tree", []string{"--help=false", "--version=false"}},
		{"negated-early", "tree", []string{"--no-help", "--no-version"}},
		{"unknown-repeat", "tree", []string{"--blatzk=1", "--blatzk=2", "ignored"}},
		{"abbreviated-json", "json", []string{"--jso"}},
		{"json-first", "json", []string{"--summary", "--markdown", "--csv", "--json"}},
		{"csv-second", "csv", []string{"--summary", "--markdown", "--csv"}},
		{"markdown-third", "markdown", []string{"--summary", "--markdown"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			// cwd is the genuine installed fixture for no-argument/default-start cases.
			out, stderr, status := invokeCLI(t, bin, scanRoot, tt.flags...)
			want := substituteFixture(t, verifiedFixture(t, root, c.Files[tt.mode+".stdout"]), map[string]string{"<ROOT>": scanRoot})
			if status != 0 || !bytes.Equal(out, want) || len(stderr) != 0 {
				t.Fatalf("status=%d stdout=%q want=%q stderr=%q", status, out, want, stderr)
			}
		})
	}
}

func TestExecutableEffectiveCustomPath(t *testing.T) {
	bin := buildCLI(t)
	cwd := t.TempDir()
	for path, data := range map[string]string{"package.json": `{"name":"pkg","version":"1.0.0","license":"MIT"}`, "format.json": `{"name":true}`} {
		if err := os.WriteFile(filepath.Join(cwd, path), []byte(data), 0666); err != nil {
			t.Fatal(err)
		}
	}
	out, stderr, status := invokeCLI(t, bin, cwd, "--csv", "--customPath", "format.json", "--csvComponentPrefix", "unit")
	if status != 0 || len(stderr) != 0 || string(out) != "\"component\",\"module name\",\"name\"\n\"unit\",\"pkg@1.0.0\",\"pkg\"\n" {
		t.Fatalf("status=%d stdout=%q stderr=%q", status, out, stderr)
	}
}

func TestExecutableSelectionFlags(t *testing.T) {
	bin := buildCLI(t)
	root, m := loadFixtureManifest(t)
	var c fixtureCase
	for _, v := range m.Cases {
		if v.ID == "I-all" {
			c = v
		}
	}
	scanRoot := fixturePath(t, root, c.InstalledTree)
	for _, tt := range []struct {
		flag, value     string
		present, absent []string
	}{
		{"packages", "dep@1.0.0", []string{"dep@1.0.0"}, []string{"app@1.0.0", "extra@1.0.0"}},
		{"excludePackages", "dep@1.0.0", []string{"app@1.0.0", "extra@1.0.0"}, []string{"dep@1.0.0"}},
		{"exclude", "MIT", []string{"dep@1.0.0", "extra@1.0.0"}, []string{"app@1.0.0"}},
		{"onlyunknown", "true", nil, []string{"app@1.0.0", "dep@1.0.0", "extra@1.0.0"}},
	} {
		t.Run(tt.flag, func(t *testing.T) {
			out, stderr, status := invokeCLI(t, bin, t.TempDir(), "--start", scanRoot, "--json", "--"+tt.flag+"="+tt.value)
			if status != 0 {
				t.Fatalf("%d %s", status, stderr)
			}
			for _, key := range tt.present {
				if !strings.Contains(string(out), key) {
					t.Fatalf("missing %s: %s", key, out)
				}
			}
			for _, key := range tt.absent {
				if strings.Contains(string(out), key) {
					t.Fatalf("unexpected %s: %s", key, out)
				}
			}
			if tt.flag == "onlyunknown" && (!strings.Contains(string(stderr), "Found error\n") || string(out) != "{}\n\n") {
				t.Fatalf("callback did not render: %q %q", out, stderr)
			}
		})
	}
}

func TestExecutableDerivationFlags(t *testing.T) {
	bin := buildCLI(t)
	cwd := t.TempDir()
	if err := os.WriteFile(filepath.Join(cwd, "package.json"), []byte(`{"name":"private-pkg","version":"1.0.0","private":true}`), 0666); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cwd, "LICENSE"), []byte("Permission is hereby granted, free of charge"), 0666); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name                  string
		flags                 []string
		contains, notContains string
	}{
		{"relative", []string{"--relativeLicensePath"}, `"licenseFile": "LICENSE"`, cwd + "/LICENSE"},
		{"absolute", nil, cwd + "/LICENSE", ""},
		{"unknown", []string{"--unknown"}, `"dependencyPath":`, ""},
		{"private-removal", []string{"--excludePrivatePackages"}, "{}\n\n", "private-pkg@1.0.0"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			argv := append([]string{"--json"}, tt.flags...)
			out, stderr, status := invokeCLI(t, bin, cwd, argv...)
			if status != 0 || len(stderr) != 0 || !strings.Contains(string(out), tt.contains) || (tt.notContains != "" && strings.Contains(string(out), tt.notContains)) {
				t.Fatalf("%d %q %q", status, out, stderr)
			}
		})
	}
}

func TestExecutableCommaWarningContinues(t *testing.T) {
	bin := buildCLI(t)
	root, m := loadFixtureManifest(t)
	var c fixtureCase
	for _, v := range m.Cases {
		if v.ID == "I-all" {
			c = v
		}
	}
	scanRoot := fixturePath(t, root, c.InstalledTree)
	out, stderr, status := invokeCLI(t, bin, scanRoot, "--json", "--failOn", "MIT,ISC")
	want := substituteFixture(t, verifiedFixture(t, root, c.Files["json.stdout"]), map[string]string{"<ROOT>": scanRoot})
	warning := "Warning: As of v17 the --failOn argument takes semicolons as delimeters instead of commas (some license names can contain commas)\n"
	if status != 0 || !bytes.Equal(out, want) || string(stderr) != warning {
		t.Fatalf("%d %q %q", status, out, stderr)
	}
}
