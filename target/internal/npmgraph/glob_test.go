package npmgraph

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"syscall"
	"testing"
)

func TestGlobReadDir(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"b", "a"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	got, err := globReadDir(dir)
	if err != nil || !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Fatalf("%v %v", got, err)
	}
	got, err = globReadDir(filepath.Join(dir, "missing"))
	if err != nil || len(got) != 0 {
		t.Fatalf("%v %v", got, err)
	}
	for _, code := range []error{syscall.ENOENT, syscall.ELOOP, syscall.ENAMETOOLONG} {
		got, err = globReadDirWith(dir, func(string) ([]os.DirEntry, error) { return nil, code })
		if err != nil || len(got) != 0 {
			t.Fatalf("%v: %v %v", code, got, err)
		}
	}
	_, err = globReadDirWith(dir, func(string) ([]os.DirEntry, error) { return nil, syscall.EACCES })
	if !errors.Is(err, syscall.EACCES) {
		t.Fatalf("permission: %v", err)
	}
}

func TestGlobProcessLiteral(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "server.js")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	got, err := globProcessLiteral(dir, "server.js")
	if err != nil || !reflect.DeepEqual(got, []string{"server.js"}) {
		t.Fatalf("%v %v", got, err)
	}
	got, err = globProcessLiteral(dir, "absent")
	if err != nil || len(got) != 0 {
		t.Fatalf("%v %v", got, err)
	}
	if err := os.Chmod(dir, 0111); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0700)
	got, err = globProcessLiteral(dir, "server.js")
	if err != nil || !reflect.DeepEqual(got, []string{"server.js"}) {
		t.Fatalf("%v %v", got, err)
	}
	got, err = globProcessLiteralWith(dir, "server.js", func(string) (os.FileInfo, error) { return nil, syscall.EACCES })
	if err != nil || !reflect.DeepEqual(got, []string{"server.js"}) {
		t.Fatalf("%v %v", got, err)
	}
}

func TestGlobProcessSegment(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.gyp", "b.txt", ".hidden.gyp"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	segment, err := parseNpmPatternSegment("*.gyp", matchOptions{})
	if err != nil {
		t.Fatal(err)
	}
	got, err := globProcessSegment(dir, segment)
	if err != nil || !reflect.DeepEqual(got, []string{"a.gyp"}) {
		t.Fatalf("%v %v", got, err)
	}
	segment, err = parseNpmPatternSegment("*.gyp", matchOptions{dot: true})
	if err != nil {
		t.Fatal(err)
	}
	got, err = globProcessSegment(dir, segment)
	if err != nil || !reflect.DeepEqual(got, []string{".hidden.gyp", "a.gyp"}) {
		t.Fatalf("%v %v", got, err)
	}
}

func TestGlobProcessGlobstar(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	for name, body := range map[string]string{
		"x.1": "x", "sub/y.1": "y", ".hidden/z.1": "z",
	} {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(outside, "deep"), 0755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"manual.1", "deep/not-followed.1"} {
		if err := os.WriteFile(filepath.Join(outside, name), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(outside, filepath.Join(dir, "linked")); err != nil {
		t.Fatal(err)
	}
	rest, err := parseNpmPatternSegment("*.[0-9]", matchOptions{})
	if err != nil {
		t.Fatal(err)
	}
	got, err := globProcessGlobstar(dir, []segmentPattern{rest})
	want := []string{"linked/manual.1", "sub/y.1", "x.1"}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("%v %v", got, err)
	}
}

func TestGlobstarMissingListingDoesNotEmitRoot(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "loop")
	if err := os.Symlink("loop", link); err != nil {
		t.Fatal(err)
	}
	got, err := globProcessGlobstar(link, nil)
	if err != nil || len(got) != 0 {
		t.Fatalf("%v %v", got, err)
	}
}
