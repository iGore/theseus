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

func TestExecutableDebugCallbackAndTerminalChannels(t *testing.T) {
	bin := buildCLI(t)
	cwd := t.TempDir()
	// No packages: pending callback error is debugged, then diagnosed, yet the
	// empty JSON report must reach delivery and status remains zero.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "--json")
	cmd.Dir = cwd
	cmd.Env = []string{"PATH=" + filepath.Dir(bin), "HOME=" + cwd, "FORCE_COLOR=0", "DEBUG=license-checker:*", "DEBUG_HIDE_DATE=true", "DEBUG_COLORS=false"}
	var out, stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "license-checker:log scanning") || !strings.HasSuffix(out.String(), "{}\n\n") {
		t.Fatalf("debug/report stdout=%q", out.String())
	}
	debug := strings.Index(stderr.String(), "license-checker:error")
	callback := strings.Index(stderr.String(), "Found error\n")
	if debug < 0 || callback <= debug || !strings.Contains(stderr.String(), "No packages found in this path..") {
		t.Fatalf("stderr order=%q", stderr.String())
	}
	// A null loaded format is error-as-data until derivation uses it. Terminal
	// errors never emit Found error and never create a report destination.
	if err := os.WriteFile(filepath.Join(cwd, "package.json"), []byte(`{"name":"pkg","version":"1.0.0","license":"MIT"}`), 0666); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cwd, "format.json"), []byte("null"), 0666); err != nil {
		t.Fatal(err)
	}
	stdout, errout, status := invokeCLI(t, bin, cwd, "--json", "--customPath", "format.json", "--out", "report")
	if status != 1 || len(stdout) != 0 || bytes.Contains(errout, []byte("Found error")) || !bytes.Contains(errout, []byte(`kind: "Type"`)) {
		t.Fatalf("terminal %d %q %q", status, stdout, errout)
	}
	if _, err := os.Stat(filepath.Join(cwd, "report")); !os.IsNotExist(err) {
		t.Fatal("terminal delivered", err)
	}
}
