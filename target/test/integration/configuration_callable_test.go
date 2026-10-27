package integration

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// Complements normalized P production with real executable customPath refresh.
// These are rule-derived assertions, not newly captured/generated goldens.
func TestExecutableEffectiveFormatValueChannels(t *testing.T) {
	bin := buildCLI(t)
	for _, tt := range []struct {
		name, config, want string
		write              bool
		status             int
	}{
		{"false", "false", "\"module name\",\"license\",\"repository\"\n\"pkg@1.0.0\",\"MIT\",\"\"\n", true, 0},
		{"zero", "0", "\"module name\",\"license\",\"repository\"\n\"pkg@1.0.0\",\"MIT\",\"\"\n", true, 0},
		{"empty", "{}", "\"module name\",\"license\",\"repository\"\n\"pkg@1.0.0\",\"MIT\",\"\"\n", true, 0},
		{"missing-error-data", "", "\"module name\",\"license\",\"repository\"\n\"pkg@1.0.0\",\"MIT\",\"\"\n", false, 0},
		{"parse-error-data", "bad", "\"module name\",\"license\",\"repository\"\n\"pkg@1.0.0\",\"MIT\",\"\"\n", true, 0},
		{"false-column", `{"name":false}`, "\"module name\",\"name\"\n\"pkg@1.0.0\",\"undefined\"\n", true, 0},
		{"null-terminal", "null", "", true, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cwd := t.TempDir()
			if err := os.WriteFile(filepath.Join(cwd, "package.json"), []byte(`{"name":"pkg","version":"1.0.0","license":"MIT"}`), 0600); err != nil {
				t.Fatal(err)
			}
			if tt.write {
				if err := os.WriteFile(filepath.Join(cwd, "format.json"), []byte(tt.config), 0600); err != nil {
					t.Fatal(err)
				}
			}
			stdout, stderr, status := invokeCLI(t, bin, cwd, "--csv", "--customPath", "format.json")
			if status != tt.status || !bytes.Equal(stdout, []byte(tt.want)) {
				t.Fatalf("%d %q %q", status, stdout, stderr)
			}
			if tt.status == 0 && len(stderr) != 0 {
				t.Fatalf("ErrorValue emitted: %q", stderr)
			}
			if tt.status != 0 && (bytes.Contains(stderr, []byte("Found error")) || !bytes.Contains(stderr, []byte(`kind: "Type"`))) {
				t.Fatalf("terminal channel: %q", stderr)
			}
		})
	}
}
