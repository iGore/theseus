package report

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/localfs"
	"theseus/license-checker/internal/records"
)

// faultFS makes races and permission failures deterministic even when tests run as root.
type faultFS struct {
	localfs.OS
	mkdirFail, writeFail, readFail, existsPath string
	mkdirErr, writeErr, readErr                error
}

func (f faultFS) Mkdir(path string, mode os.FileMode) error {
	if path == f.mkdirFail {
		return &os.PathError{Op: "mkdir", Path: path, Err: f.mkdirErr}
	}
	return f.OS.Mkdir(path, mode)
}
func (f faultFS) WriteFile(path string, b []byte, mode os.FileMode) error {
	if path == f.writeFail {
		return &os.PathError{Op: "open", Path: path, Err: f.writeErr}
	}
	return f.OS.WriteFile(path, b, mode)
}
func (f faultFS) Exists(path string) bool {
	if path == f.existsPath {
		return true
	}
	return f.OS.Exists(path)
}
func (f faultFS) ReadFile(path string) ([]byte, error) {
	if path == f.readFail {
		return nil, &os.PathError{Op: "open", Path: path, Err: f.readErr}
	}
	return f.OS.ReadFile(path)
}
func TestFilesystemFaultVectors(t *testing.T) {
	root := t.TempDir()
	secure := filepath.Join(root, "secure")
	if e := os.Mkdir(secure, 0755); e != nil {
		t.Fatal(e)
	}
	d := filepath.Join(root, "desk", "node_modules", "d", "LICENSE")
	if e := os.MkdirAll(filepath.Dir(d), 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(d, []byte("D"), 0600); e != nil {
		t.Fatal(e)
	}
	missingBeforeD := "no license file found for: @team/a@1.0.0\nno license file found for: b@1.0.0\nno license file found for: c@1.0.0\n"
	for _, tc := range []struct {
		name             string
		fs               faultFS
		out, files, diag string
		rows             *records.Set
	}{
		{name: "denied open", fs: faultFS{writeFail: filepath.Join(secure, "report.md"), writeErr: syscall.EACCES}, out: filepath.Join(secure, "report.md"), diag: "Error: EACCES: permission denied, open '" + filepath.Join(secure, "report.md") + "'\n", rows: records.NewSet()},
		{name: "denied mkdir", fs: faultFS{mkdirFail: filepath.Join(secure, "sub"), mkdirErr: syscall.EACCES}, out: filepath.Join(secure, "sub", "report.md"), diag: "Error: EACCES: permission denied, mkdir '" + filepath.Join(secure, "sub") + "'\n", rows: records.NewSet()},
		{name: "removed after exists", fs: faultFS{existsPath: d, readFail: d, readErr: syscall.ENOENT}, files: filepath.Join(root, "race-copies"), diag: missingBeforeD + "Error: ENOENT: no such file or directory, open '" + d + "'\n", rows: fixtureRows()},
		{name: "denied after exists", fs: faultFS{existsPath: d, readFail: d, readErr: syscall.EACCES}, files: filepath.Join(root, "denied-copies"), diag: missingBeforeD + "Error: EACCES: permission denied, open '" + d + "'\n", rows: fixtureRows()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.files != "" {
				row, _ := tc.rows.Get("d@1.0.0")
				row.Set("licenseFile", jsvalue.String(d))
			}
			var stdout, stderr bytes.Buffer
			cb := Callback{Renderer: Renderer{}, Sink: Sink{FS: tc.fs, Cwd: filepath.Join(root, "desk"), Stdout: &stdout, Stderr: &stderr}, Options: Options{Markdown: true, Out: tc.out, Files: tc.files}}
			err := cb.Deliver(nil, tc.rows)
			if err == nil {
				t.Fatal("expected failure")
			}
			fmt.Fprintln(&stderr, err)
			if stdout.Len() != 0 || stderr.String() != tc.diag {
				t.Fatalf("stdout %q stderr %q", stdout.String(), stderr.String())
			}
			if tc.files != "" {
				if _, e := os.Stat(tc.files); e != nil {
					t.Fatal(e)
				}
				if _, e := os.Stat(filepath.Join(tc.files, "d@1.0.0-LICENSE.txt")); !os.IsNotExist(e) {
					t.Fatal("unexpected copy", e)
				}
			}
		})
	}
}

func TestFilesystemExistingPaths(t *testing.T) {
	root := t.TempDir()
	occupied := filepath.Join(root, "occupied")
	if e := os.WriteFile(occupied, []byte("x"), 0600); e != nil {
		t.Fatal(e)
	}
	for _, tc := range []struct {
		name string
		rows *records.Set
		opts Options
		want string
	}{{"files empty", records.NewSet(), Options{Files: occupied}, "Error: EEXIST: file already exists, mkdir '" + occupied + "'\n"}, {"files fixture", fixtureRows(), Options{Files: occupied}, "Error: EEXIST: file already exists, mkdir '" + occupied + "'\n"}, {"output directory", records.NewSet(), Options{Markdown: true, Out: root}, "Error: EISDIR: illegal operation on a directory, open '" + root + "'\n"}} {
		t.Run(tc.name, func(t *testing.T) {
			var out, errout bytes.Buffer
			cb := Callback{Sink: Sink{Stdout: &out, Stderr: &errout}, Options: tc.opts}
			e := cb.Deliver(nil, tc.rows)
			if e == nil {
				t.Fatal("expected error")
			}
			fmt.Fprintln(&errout, e)
			if out.Len() != 0 || errout.String() != tc.want {
				t.Fatalf("out %q stderr %q", out.String(), errout.String())
			}
		})
	}
}
