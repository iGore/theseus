package delivery

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestFormatSinkError(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want string
	}{
		{&os.PathError{Op: "mkdir", Path: "/export", Err: syscall.EEXIST}, "Error: EEXIST: file already exists, mkdir '/export'"},
		{&os.PathError{Op: "open", Path: "/export/report.json", Err: syscall.EISDIR}, "Error: EISDIR: illegal operation on a directory, open '/export/report.json'"},
		{&os.PathError{Op: "read", Err: syscall.EISDIR}, "Error: EISDIR: illegal operation on a directory, read"},
		{&os.PathError{Op: "open", Path: "node_modules/kappa/README.md", Err: syscall.EACCES}, "Error: EACCES: permission denied, open 'node_modules/kappa/README.md'"},
		{&os.PathError{Op: "mkdir", Path: "/export/" + strings.Repeat("a", 256), Err: syscall.ENAMETOOLONG}, "Error: ENAMETOOLONG: name too long, mkdir '/export/" + strings.Repeat("a", 256) + "'"},
		{&os.PathError{Op: "open", Path: "/busy", Err: syscall.EBUSY}, "Error: EBUSY: " + syscall.EBUSY.Error() + ", open '/busy'"},
	} {
		got := FormatSinkError(tc.err)
		if got != tc.want {
			t.Fatalf("got %q want %q", got, tc.want)
		}
	}
}

func TestFormatSinkErrorRealNameTooLong(t *testing.T) {
	path := filepath.Join(t.TempDir(), strings.Repeat("a", 256))
	err := os.Mkdir(path, 0777)
	if !errors.Is(err, syscall.ENAMETOOLONG) {
		t.Fatalf("mkdir: %v", err)
	}
	want := "Error: ENAMETOOLONG: name too long, mkdir '" + path + "'"
	if got := FormatSinkError(err); got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}
