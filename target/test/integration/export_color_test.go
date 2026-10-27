package integration

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Selected color-manifest application rules only, not a full historical ANSI
// filename promise. Files must observe the post-render object, including the
// disabled-global same-key deletion; Out inhibits that mutation even when lost.
func TestExecutableExportSelectedColorRules(t *testing.T) {
	bin := buildCLI(t)
	for _, tt := range []struct {
		name, force, key string
		out              bool
	}{
		{"disabled-global-same-key-delete", "0", "", false},
		{"normal-key", "1", "\x1b[34mpkg\x1b[39m\x1b[2m@\x1b[22m\x1b[32m1.0.0\x1b[39m", false},
		{"out-suppresses", "1", "pkg@1.0.0", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cwd := t.TempDir()
			for name, text := range map[string]string{"package.json": `{"name":"pkg","version":"1.0.0","license":"MIT"}`, "LICENSE": "raw\x00\xff\r\n"} {
				if err := os.WriteFile(filepath.Join(cwd, name), []byte(text), 0600); err != nil {
					t.Fatal(err)
				}
			}
			argv := []string{"--color", "--files", "licenses"}
			if tt.out {
				argv = append(argv, "--out", "ignored")
			}
			cmd := exec.CommandContext(context.Background(), bin, argv...)
			cmd.Dir = cwd
			cmd.Env = []string{"PATH=" + filepath.Dir(bin), "HOME=" + cwd, "TERM=dumb", "FORCE_COLOR=" + tt.force, "DEBUG="}
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
			if err := cmd.Run(); err != nil || stdout.Len() != 0 || stderr.Len() != 0 {
				t.Fatal(err, stdout.String(), stderr.String())
			}
			entries, err := os.ReadDir(filepath.Join(cwd, "licenses"))
			if err != nil {
				t.Fatal(err)
			}
			if tt.key == "" {
				if len(entries) != 0 {
					t.Fatal(entries)
				}
				return
			}
			if len(entries) != 1 || entries[0].Name() != tt.key+"-LICENSE.txt" {
				t.Fatal(entries)
			}
			b, err := os.ReadFile(filepath.Join(cwd, "licenses", entries[0].Name()))
			if err != nil || !bytes.Equal(b, []byte("raw\x00\xff\r\n")) {
				t.Fatal(b, err)
			}
			if _, err = os.Stat(filepath.Join(cwd, "ignored")); !os.IsNotExist(err) {
				t.Fatal("out was written", err)
			}
		})
	}
}
