package fileio

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func TestAllNativeCancellationAndFailureOperations(t *testing.T) {
	f := OS{CWD: t.TempDir()}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for name, op := range map[string]func() error{
		"read":     func() error { _, e := f.ReadFile(ctx, "x"); return e },
		"stat":     func() error { _, e := f.Stat(ctx, "x"); return e },
		"lstat":    func() error { _, e := f.Lstat(ctx, "x"); return e },
		"realpath": func() error { _, e := f.Realpath(ctx, "x"); return e },
		"listing":  func() error { _, e := f.ReadDirNames(ctx, "x"); return e },
		"mkdir":    func() error { return f.MkdirAll(ctx, "x") },
		"write":    func() error { return f.WriteFile(ctx, "x", nil) },
	} {
		if err := op(); !errors.Is(err, context.Canceled) {
			t.Fatal(name, err)
		}
	}
	if f.Absolute("/absolute") != "/absolute" || f.Absolute("nested") != filepath.Join(f.CWD, "nested") {
		t.Fatal("cwd resolution")
	}
	c := context.Background()
	if err := f.WriteFile(c, "file", []byte("data")); err != nil {
		t.Fatal(err)
	}
	if err := f.MkdirAll(c, "file/child"); err == nil {
		t.Fatal("mkdir under file")
	}
	if err := f.WriteFile(c, "file/child", nil); err == nil {
		t.Fatal("write under file")
	}
	if _, err := f.ReadDirNames(c, "file"); err == nil {
		t.Fatal("list file")
	}
	if _, err := f.ReadDirNames(c, "absent"); err == nil {
		t.Fatal("list absent")
	}
}

func TestNodeReplacementDecoding(t *testing.T) {
	for _, x := range []struct {
		bytes []byte
		want  string
	}{
		{[]byte("valid 😀"), "valid 😀"}, {[]byte{0xff, 0xfe}, "��"},
		{[]byte{0xe2, 0x82}, "�"}, {[]byte{0xe2, 0x82, 'A'}, "�A"},
		{[]byte{0xed, 0xa0, 0x80}, "���"}, {[]byte{0xf0, 0x9f, 0x98, 0x80}, "😀"},
	} {
		if got := DecodeUTF8(x.bytes); got != x.want {
			t.Fatalf("%x -> %q", x.bytes, got)
		}
	}
}
