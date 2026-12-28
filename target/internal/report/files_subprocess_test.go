package report

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"

	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/localfs"
	"theseus/license-checker/internal/records"
)

// raceOS delegates the existence check and read to the OS; the mutation occurs
// synchronously between those real operations. It is compiled into tests only.
type raceOS struct {
	localfs.OS
	target, action string
	checked        bool
}

func (f *raceOS) Exists(path string) bool {
	exists := f.OS.Exists(path)
	if path == f.target {
		if !exists {
			fmt.Fprintln(os.Stderr, "test precondition: real existence check failed")
			os.Exit(2)
		}
		if _, err := f.OS.ReadFile(path); err != nil {
			fmt.Fprintln(os.Stderr, "test precondition: source not initially readable:", err)
			os.Exit(2)
		}
		f.checked = true
		var err error
		if f.action == "remove" {
			err = os.Remove(path)
		} else {
			err = os.Chmod(path, 0)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "test precondition: mutation failed:", err)
			os.Exit(2)
		}
	}
	return exists
}
func (f *raceOS) ReadFile(path string) ([]byte, error) {
	b, err := f.OS.ReadFile(path)
	if path == f.target {
		expected := syscall.ENOENT
		if f.action == "deny" {
			expected = syscall.EACCES
		}
		if !f.checked || !errors.Is(err, expected) {
			fmt.Fprintf(os.Stderr, "test precondition: real read error %v, want %v after exists=%v\n", err, expected, f.checked)
			os.Exit(2)
		}
	}
	return b, err
}
func TestCopyRaceSubprocess(t *testing.T) {
	if action := os.Getenv("REPORT_RACE_CHILD"); action != "" {
		if os.Geteuid() == 0 {
			fmt.Fprintln(os.Stderr, "test precondition: child must be unprivileged")
			os.Exit(2)
		}
		source := os.Getenv("REPORT_RACE_SOURCE")
		destination := os.Getenv("REPORT_RACE_DEST")
		rows := records.NewSet()
		for _, key := range []string{"@team/a@1.0.0", "b@1.0.0", "c@1.0.0", "d@1.0.0"} {
			row := jsvalue.NewObject()
			if key == "d@1.0.0" {
				row.Set("licenseFile", jsvalue.String(source))
			}
			rows.Set(key, row)
		}
		fs := &raceOS{target: source, action: action}
		cb := Callback{Sink: Sink{FS: fs, Stdout: os.Stdout, Stderr: os.Stderr}, Options: Options{JSON: true, Files: destination}}
		err := cb.Deliver(nil, rows)
		if err == nil {
			fmt.Fprintln(os.Stderr, "test precondition: expected copy error")
			os.Exit(2)
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, tc := range []struct{ action, code, description string }{{"remove", "ENOENT", "no such file or directory"}, {"deny", "EACCES", "permission denied"}} {
		t.Run(tc.action, func(t *testing.T) {
			// When root, use a traversable directory and run a copied test binary as nobody.
			var root string
			var err error
			if os.Geteuid() == 0 {
				root, err = os.MkdirTemp("/tmp", "report-race-")
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { os.RemoveAll(root) })
				if err = os.Chmod(root, 0755); err != nil {
					t.Fatal(err)
				}
			} else {
				root = t.TempDir()
			}
			source := filepath.Join(root, "LICENSE")
			dest := filepath.Join(root, "copies")
			if err = os.WriteFile(source, []byte("license\n"), 0600); err != nil {
				t.Fatal(err)
			}
			exe, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			if os.Geteuid() == 0 {
				if err = os.Chown(root, 65534, 65534); err != nil {
					t.Fatal(err)
				}
				if err = os.Chown(source, 65534, 65534); err != nil {
					t.Fatal(err)
				}
				b, e := os.ReadFile(exe)
				if e != nil {
					t.Fatal(e)
				}
				exe = filepath.Join(root, "test-child")
				if e = os.WriteFile(exe, b, 0755); e != nil {
					t.Fatal(e)
				}
			}
			cmd := exec.Command(exe, "-test.run=^TestCopyRaceSubprocess$")
			cmd.Env = append(os.Environ(), "REPORT_RACE_CHILD="+tc.action, "REPORT_RACE_SOURCE="+source, "REPORT_RACE_DEST="+dest)
			if os.Geteuid() == 0 {
				cmd.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: 65534, Gid: 65534}}
			}
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
			err = cmd.Run()
			exit, ok := err.(*exec.ExitError)
			want := "no license file found for: @team/a@1.0.0\nno license file found for: b@1.0.0\nno license file found for: c@1.0.0\nError: " + tc.code + ": " + tc.description + ", open '" + source + "'\n"
			if !ok || exit.ExitCode() != 1 || stdout.Len() != 0 || stderr.String() != want {
				t.Fatalf("exit=%v stdout=%q stderr=%q want=%q", err, stdout.String(), stderr.String(), want)
			}
			entries, err := os.ReadDir(dest)
			if err != nil || len(entries) != 0 {
				t.Fatalf("copy base entries=%v err=%v", entries, err)
			}
			if tc.action == "remove" {
				if _, err = os.Stat(source); !os.IsNotExist(err) {
					t.Fatalf("source still present: %v", err)
				}
			} else {
				info, e := os.Stat(source)
				if e != nil || info.Mode().Perm() != 0 {
					t.Fatalf("permissions %v %v", info, e)
				}
				if e = os.Chmod(source, 0600); e != nil {
					t.Fatal(e)
				}
			}
		})
	}
}
