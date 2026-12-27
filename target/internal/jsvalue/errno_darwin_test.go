//go:build darwin

package jsvalue

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestMapAllDarwinErrnos(t *testing.T) {
	// Darwin's EWOULDBLOCK aliases EAGAIN, and ELAST aliases EQFULL.
	// The canonical names for those indistinguishable values are used here.
	names := []string{
		"", "EPERM", "ENOENT", "ESRCH", "EINTR", "EIO", "ENXIO", "E2BIG", "ENOEXEC", "EBADF", "ECHILD",
		"EDEADLK", "ENOMEM", "EACCES", "EFAULT", "ENOTBLK", "EBUSY", "EEXIST", "EXDEV", "ENODEV", "ENOTDIR",
		"EISDIR", "EINVAL", "ENFILE", "EMFILE", "ENOTTY", "ETXTBSY", "EFBIG", "ENOSPC", "ESPIPE", "EROFS",
		"EMLINK", "EPIPE", "EDOM", "ERANGE", "EAGAIN", "EINPROGRESS", "EALREADY", "ENOTSOCK", "EDESTADDRREQ", "EMSGSIZE",
		"EPROTOTYPE", "ENOPROTOOPT", "EPROTONOSUPPORT", "ESOCKTNOSUPPORT", "ENOTSUP", "EPFNOSUPPORT", "EAFNOSUPPORT", "EADDRINUSE", "EADDRNOTAVAIL", "ENETDOWN",
		"ENETUNREACH", "ENETRESET", "ECONNABORTED", "ECONNRESET", "ENOBUFS", "EISCONN", "ENOTCONN", "ESHUTDOWN", "ETOOMANYREFS", "ETIMEDOUT",
		"ECONNREFUSED", "ELOOP", "ENAMETOOLONG", "EHOSTDOWN", "EHOSTUNREACH", "ENOTEMPTY", "EPROCLIM", "EUSERS", "EDQUOT", "ESTALE",
		"EREMOTE", "EBADRPC", "ERPCMISMATCH", "EPROGUNAVAIL", "EPROGMISMATCH", "EPROCUNAVAIL", "ENOLCK", "ENOSYS", "EFTYPE", "EAUTH",
		"ENEEDAUTH", "EPWROFF", "EDEVERR", "EOVERFLOW", "EBADEXEC", "EBADARCH", "ESHLIBVERS", "EBADMACHO", "ECANCELED", "EIDRM",
		"ENOMSG", "EILSEQ", "ENOATTR", "EBADMSG", "EMULTIHOP", "ENODATA", "ENOLINK", "ENOSR", "ENOSTR", "EPROTO",
		"ETIME", "EOPNOTSUPP", "ENOPOLICY", "ENOTRECOVERABLE", "EOWNERDEAD", "EQFULL",
	}
	for n := 1; n < len(names); n++ {
		t.Run(names[n], func(t *testing.T) {
			err := fmt.Errorf("outer: %w", &os.PathError{Op: "open", Path: "file", Err: syscall.Errno(n)})
			o := MapReadError("file", err).Data.(*Object)
			code, ok := o.Get("code")
			if !ok || code.Data != names[n] {
				t.Fatalf("code %v want %s", code, names[n])
			}
			num, ok := o.Get("errno")
			if !ok || num.Data != -float64(n) {
				t.Fatalf("errno %v want %d", num, -n)
			}
		})
	}
}

func TestMapReadErrorSymlinkLoop(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "loop")
	if err := os.Symlink("loop", path); err != nil {
		t.Fatal(err)
	}
	outR, outW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	errR, errW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	oldOut, oldErr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = outW, errW
	_, readErr := os.ReadFile(path)
	var v Value
	if readErr != nil {
		v = MapReadError(path, readErr)
	}
	os.Stdout, os.Stderr = oldOut, oldErr
	outW.Close()
	errW.Close()
	stdout, _ := io.ReadAll(outR)
	stderr, _ := io.ReadAll(errR)
	outR.Close()
	errR.Close()
	if readErr == nil {
		t.Fatal("expected symlink loop error")
	}
	if len(stdout) != 0 || len(stderr) != 0 {
		t.Fatalf("stdout %q stderr %q", stdout, stderr)
	}
	o := v.Data.(*Object)
	for key, want := range map[string]any{"code": "ELOOP", "errno": float64(-62), "syscall": "open", "path": path} {
		got, ok := o.Get(key)
		if !ok || got.Data != want {
			t.Fatalf("%s: got %v want %v", key, got, want)
		}
	}
	for _, k := range []string{"code", "errno", "syscall", "path"} {
		found := false
		for _, own := range o.OwnKeys() {
			if own == k {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("%s not enumerable", k)
		}
	}
}
