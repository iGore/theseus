package integration

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestExecutableManifestEnvelopeStreams(t *testing.T) {
	bin := buildCLI(t)
	for _, tt := range []struct {
		raw           string
		status        int
		callback, dep bool
	}{
		{`[]`, 0, true, false}, {`[null,1]`, 0, true, false}, {`true`, 0, false, true}, {`0`, 0, false, true}, {`"abc"`, 0, false, true}, {`null`, 1, false, false},
	} {
		t.Run(tt.raw, func(t *testing.T) {
			dir := t.TempDir()
			child := filepath.Join(dir, "node_modules", "dep")
			if err := os.MkdirAll(child, 0700); err != nil {
				t.Fatal(err)
			}
			for p, body := range map[string]string{filepath.Join(dir, "package.json"): tt.raw, filepath.Join(child, "package.json"): `{"name":"dep","version":"1.0.0","license":"ISC"}`} {
				if err := os.WriteFile(p, []byte(body), 0600); err != nil {
					t.Fatal(err)
				}
			}
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, bin, "--json", "--production")
			cmd.Dir = dir
			cmd.Env = []string{"PATH=" + filepath.Dir(bin), "HOME=" + dir, "FORCE_COLOR=0", "DEBUG=license-checker:*", "DEBUG_HIDE_DATE=true", "DEBUG_COLORS=false"}
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
			err := cmd.Run()
			status := 0
			if err != nil {
				exit, ok := err.(*exec.ExitError)
				if !ok {
					t.Fatal(err)
				}
				status = exit.ExitCode()
			}
			out, se := stdout.String(), stderr.String()
			if status != tt.status || !strings.HasPrefix(out, "license-checker:log scanning ") {
				t.Fatalf("streams %d %q %q", status, out, se)
			}
			if strings.Contains(se, "No description") || strings.Contains(se, "No repository field") || strings.Contains(se, "No README data") {
				t.Fatal("read-installed must suppress normalizer warnings")
			}
			if strings.Contains(out, `"dep@1.0.0"`) != tt.dep || strings.Contains(se, "Found error\n") != tt.callback {
				t.Fatalf("recovery streams %q %q", out, se)
			}
			if tt.callback {
				if !strings.HasSuffix(out, "{}\n\n") || strings.Index(se, "license-checker:error") < 0 || strings.Index(se, "Found error\n") <= strings.Index(se, "license-checker:error") {
					t.Fatalf("debug before callback before report: %q %q", out, se)
				}
			}
			if tt.status == 1 && (strings.Contains(out, "{\n") || !strings.Contains(se, "data.scripts") || strings.Contains(se, "license-checker:error")) {
				t.Fatalf("uncaught extras became callback/report: %q %q", out, se)
			}
		})
	}
}
