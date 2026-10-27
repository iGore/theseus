package integration

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func buildCLI(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "license-checker")
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "build", "-o", bin, "./cmd/license-checker")
	cmd.Dir = filepath.Clean(filepath.Join(fixtureRoot(t), "../../../target"))
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build target: %v\n%s", err, b)
	}
	return bin
}

func invokeCLI(t *testing.T, bin, cwd string, argv ...string) ([]byte, []byte, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, argv...)
	cmd.Dir = cwd
	cmd.Env = []string{"PATH=" + filepath.Dir(bin), "HOME=" + cwd, "TERM=dumb", "FORCE_COLOR=0", "DEBUG=", "DEBUG_HIDE_DATE=true"}
	var out, errout bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errout
	err := cmd.Run()
	status := 0
	if err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			t.Fatal(err)
		}
		status = exit.ExitCode()
	}
	if ctx.Err() != nil {
		t.Fatal(ctx.Err())
	}
	return out.Bytes(), errout.Bytes(), status
}

func TestExecutableInvocationGoldens(t *testing.T) {
	bin := buildCLI(t)
	for _, tt := range []struct {
		id   string
		argv []string
	}{
		{"D-help", []string{"--help"}}, {"D-help", []string{"-h"}},
		{"D-help", []string{"--help", "--version", "--failOn", "MIT", "--onlyAllow", "ISC"}},
		{"D-help", []string{"--help", "--failOn", "MIT,ISC", "--out", "report", "--files", "licenses", "--start", "/missing-project"}},
		{"D-version", []string{"--version"}}, {"D-version", []string{"-v"}},
		{"D-version", []string{"--no-help", "--version", "--failOn", "MIT,ISC", "--onlyAllow", "ISC"}},
		{"D-conflict", []string{"--failOn", "MIT", "--onlyAllow", "ISC"}},
	} {
		t.Run(strings.Join(tt.argv, "_"), func(t *testing.T) {
			cwd := t.TempDir()
			var m struct {
				ExpectedStatus int `json:"expectedStatus"`
			}
			base := "diagnostics/" + tt.id + "/"
			readFixtureJSON(t, fixtureRoot(t), base+"manifest.json", &m)
			out, stderr, status := invokeCLI(t, bin, cwd, tt.argv...)
			if status != m.ExpectedStatus || !bytes.Equal(out, readFixture(t, fixtureRoot(t), base+"stdout")) || !bytes.Equal(stderr, readFixture(t, fixtureRoot(t), base+"stderr")) {
				t.Fatalf("status=%d stdout=%q stderr=%q", status, out, stderr)
			}
			entries, err := os.ReadDir(cwd)
			if err != nil || len(entries) != 0 {
				t.Fatalf("early side effects: %v %v", entries, err)
			}
		})
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/bin/sh", "-c", `command -v license-checker; license-checker -v`)
	cmd.Env = []string{"PATH=" + filepath.Dir(bin), "FORCE_COLOR=0", "DEBUG="}
	var out, stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	err := cmd.Run()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 || out.String() != bin+"\n" || stderr.String() != "25.0.1\n" {
		t.Fatalf("discovery: %v %q %q", err, out.String(), stderr.String())
	}
}

// Only genuine installed-tree cases are executable report oracles. Other
// manifest cases retain their normalized-node/selection/render seams.
func TestExecutableInstalled25GoldenCells(t *testing.T) {
	bin := buildCLI(t)
	root, m := loadFixtureManifest(t)
	cells := 0
	for _, c := range m.Cases {
		if c.InstalledTree == "" {
			continue
		}
		var options map[string]any
		readFixtureJSON(t, root, c.Options, &options)
		scanRoot := fixturePath(t, root, c.InstalledTree)
		base := []string{"--start", scanRoot, "--no-color"}
		for _, flag := range []string{"production", "development", "direct"} {
			if options[flag] == true {
				base = append(base, "--"+flag)
			}
		}
		for _, mode := range []string{"tree", "json", "csv", "markdown", "summary"} {
			cells++
			t.Run(c.ID+"/"+mode, func(t *testing.T) {
				argv := append([]string{}, base...)
				if mode != "tree" {
					argv = append(argv, "--"+mode)
				}
				out, stderr, status := invokeCLI(t, bin, t.TempDir(), argv...)
				want := substituteFixture(t, verifiedFixture(t, root, c.Files[mode+".stdout"]), map[string]string{"<ROOT>": scanRoot})
				if status != 0 || !bytes.Equal(out, want) || !bytes.Equal(stderr, verifiedFixture(t, root, c.Files[mode+".stderr"])) {
					t.Fatalf("status=%d stdout=%q want=%q stderr=%q", status, out, want, stderr)
				}
			})
		}
	}
	if cells != 25 {
		t.Fatalf("installed cells=%d", cells)
	}
}
