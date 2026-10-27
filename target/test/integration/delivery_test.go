package integration

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// Genuine installed inputs, real formatting, real delivery. Expected reports
// remain the committed I-all byte files, never an earlier target invocation.
func TestExecutableDelivery20Cells(t *testing.T) {
	bin := buildCLI(t)
	root, m := loadFixtureManifest(t)
	var c fixtureCase
	for _, v := range m.Cases {
		if v.ID == "I-all" {
			c = v
		}
	}
	scanRoot := fixturePath(t, root, c.InstalledTree)
	for _, mode := range []string{"tree", "json", "csv", "markdown", "summary"} {
		for _, destination := range []string{"stdout", "out", "files", "both"} {
			t.Run(mode+"/"+destination, func(t *testing.T) {
				cwd := t.TempDir()
				outPath := filepath.Join(cwd, "report")
				files := filepath.Join(cwd, "licenses")
				argv := []string{"--start", scanRoot, "--no-color"}
				if mode != "tree" {
					argv = append(argv, "--"+mode)
				}
				if destination == "out" || destination == "both" {
					argv = append(argv, "--out", outPath)
				}
				if destination == "files" || destination == "both" {
					argv = append(argv, "--files", files)
				}
				out, stderr, status := invokeCLI(t, bin, cwd, argv...)
				if status != 0 {
					t.Fatalf("%d %s", status, stderr)
				}
				wantReport := substituteFixture(t, verifiedFixture(t, root, c.Files[mode+".report"]), map[string]string{"<ROOT>": scanRoot})
				switch destination {
				case "stdout":
					want := substituteFixture(t, verifiedFixture(t, root, c.Files[mode+".stdout"]), map[string]string{"<ROOT>": scanRoot})
					if !bytes.Equal(out, want) || len(stderr) != 0 {
						t.Fatalf("stdout=%q stderr=%q", out, stderr)
					}
				case "out":
					b, err := os.ReadFile(outPath)
					if err != nil || !bytes.Equal(b, wantReport) || len(out) != 0 || len(stderr) != 0 {
						t.Fatalf("file=%q err=%v stdout=%q stderr=%q", b, err, out, stderr)
					}
				default:
					if len(out) != 0 {
						t.Fatalf("stdout=%q", out)
					}
					if _, err := os.Stat(outPath); !os.IsNotExist(err) {
						t.Fatal("files did not beat out", err)
					}
					if entries, err := os.ReadDir(files); err != nil || len(entries) != 0 {
						t.Fatalf("export dir: %v %v", entries, err)
					}
					want := "no license file found for: app@1.0.0\nno license file found for: dep@1.0.0\nno license file found for: extra@1.0.0\n"
					if string(stderr) != want {
						t.Fatalf("stderr=%q", stderr)
					}
				}
			})
		}
	}
}

func TestExecutablePolicyDiagnosticGoldens(t *testing.T) {
	bin := buildCLI(t)
	for _, tt := range []struct {
		id   string
		args []string
	}{
		{"D-failOn", []string{"--failOn", "MIT"}},
		{"D-onlyAllow", []string{"--onlyAllow", "ISC"}},
		{"D-missing-export", []string{"--files", "licenses"}},
	} {
		t.Run(tt.id, func(t *testing.T) {
			cwd := t.TempDir()
			if err := os.WriteFile(filepath.Join(cwd, "package.json"), []byte(`{"name":"alpha","version":"1.0.0","license":"MIT"}`), 0666); err != nil {
				t.Fatal(err)
			}
			var manifest struct {
				ExpectedStatus int `json:"expectedStatus"`
			}
			base := "diagnostics/" + tt.id + "/"
			readFixtureJSON(t, fixtureRoot(t), base+"manifest.json", &manifest)
			out, stderr, status := invokeCLI(t, bin, cwd, tt.args...)
			if status != manifest.ExpectedStatus || !bytes.Equal(out, readFixture(t, fixtureRoot(t), base+"stdout")) || !bytes.Equal(stderr, readFixture(t, fixtureRoot(t), base+"stderr")) {
				t.Fatalf("status=%d stdout=%q stderr=%q", status, out, stderr)
			}
		})
	}
}

func TestExecutableBinaryExportFiveModes(t *testing.T) {
	bin := buildCLI(t)
	root := fixtureRoot(t)
	raw := readFixture(t, root, "exports/input/LICENSE.bin")
	want := readFixture(t, root, "exports/expected/@scope/pkg@1.0.0-LICENSE.txt")
	if len(want) != 10 {
		t.Fatal("binary oracle length")
	}
	for _, mode := range []string{"tree", "json", "csv", "markdown", "summary"} {
		t.Run(mode, func(t *testing.T) {
			cwd := t.TempDir()
			if err := os.WriteFile(filepath.Join(cwd, "package.json"), []byte(`{"name":"@scope/pkg","version":"1.0.0","license":"MIT"}`), 0666); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(cwd, "LICENSE"), raw, 0666); err != nil {
				t.Fatal(err)
			}
			argv := []string{"--files", "export", "--out", "ignored", "--no-color"}
			if mode != "tree" {
				argv = append(argv, "--"+mode)
			}
			out, stderr, status := invokeCLI(t, bin, cwd, argv...)
			if status != 0 || len(out) != 0 || len(stderr) != 0 {
				t.Fatalf("%d %q %q", status, out, stderr)
			}
			got, err := os.ReadFile(filepath.Join(cwd, "export/@scope/pkg@1.0.0-LICENSE.txt"))
			if err != nil || !bytes.Equal(got, want) {
				t.Fatalf("binary bytes %x %v", got, err)
			}
			if _, err := os.Stat(filepath.Join(cwd, "ignored")); !os.IsNotExist(err) {
				t.Fatal("out created", err)
			}
		})
	}
}
