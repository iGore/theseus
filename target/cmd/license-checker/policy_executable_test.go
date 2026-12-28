package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestPolicyExecutable(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "license-checker")
	if output, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build target: %v\n%s", err, output)
	}

	root := makeRealisticFixture(t)
	layout := filepath.Join(filepath.Dir(root), "layout.json")
	base := []string{"--no-color", "--json", "--relativeLicensePath", "--customPath", layout}
	failISC := "Found license defined by the --failOn flag: \"ISC\". Exiting.\n"
	allowISC := "Package \"b@1.0.0\" is licensed under \"BSD-3-Clause,MIT\" which is not permitted by the --onlyAllow flag. Exiting.\n"
	typeError := "TypeError: restricted[item].licenses.indexOf is not a function\n"

	run := func(t *testing.T, dir string, args []string, want string) {
		t.Helper()
		cmd := exec.Command(binary, args...)
		cmd.Dir = dir
		cmd.Env = []string{"HOME=" + dir, "PATH=" + os.Getenv("PATH")}
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != 1 {
			t.Fatalf("exit: %v, stdout=%q stderr=%q", err, stdout.String(), stderr.String())
		}
		if stdout.String() != "" || stderr.String() != want {
			t.Fatalf("stdout=%q stderr=%q, want stdout=%q stderr=%q", stdout.String(), stderr.String(), "", want)
		}
	}

	for _, c := range []struct {
		name string
		args []string
		want string
	}{
		{"realistic failOn ISC", []string{"--failOn", "ISC"}, failISC},
		{"realistic onlyAllow ISC", []string{"--onlyAllow", "ISC"}, allowISC},
	} {
		t.Run(c.name, func(t *testing.T) {
			args := append(append([]string{}, base...), c.args...)
			run(t, root, args, c.want)
			out := filepath.Join(t.TempDir(), "report.json")
			run(t, root, append(args, "--out", out), c.want)
			if _, err := os.Stat(out); !os.IsNotExist(err) {
				t.Fatalf("policy refusal created output file: %v", err)
			}
		})
	}

	t.Run("realistic numeric i", func(t *testing.T) {
		numericRoot := makeRealisticFixture(t)
		manifest := filepath.Join(numericRoot, "node_modules", "i", "package.json")
		if err := os.WriteFile(manifest, []byte(`{"name":"i","version":"1.0.0","licenses":[{"type":7}]}`), 0600); err != nil {
			t.Fatal(err)
		}
		numericLayout := filepath.Join(filepath.Dir(numericRoot), "layout.json")
		args := []string{"--no-color", "--json", "--relativeLicensePath", "--customPath", numericLayout, "--packages", "i@1.0.0", "--onlyAllow", "MIT"}
		run(t, numericRoot, args, typeError)
		out := filepath.Join(t.TempDir(), "report.json")
		run(t, numericRoot, append(args, "--out", out), typeError)
		if _, err := os.Stat(out); !os.IsNotExist(err) {
			t.Fatalf("policy fatal created output file: %v", err)
		}
	})

	t.Run("TC001 and TC002 assertion-preserving MIT fixture", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"synthetic-mit","version":"1.0.0","license":"MIT"}`), 0600); err != nil {
			t.Fatal(err)
		}
		for _, token := range []string{"MIT", "MIT;ISC"} {
			t.Run(token, func(t *testing.T) {
				run(t, dir, []string{"--no-color", "--failOn", token}, "Found license defined by the --failOn flag: \"MIT\". Exiting.\n")
			})
		}
	})
}
