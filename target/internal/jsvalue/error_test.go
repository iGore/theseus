package jsvalue

import (
	"fmt"
	"os"
	"strings"
	"syscall"
	"testing"
)

func TestMapReadErrorNativeMetadata(t *testing.T) {
	tests := []struct {
		name  string
		path  string
		err   error
		code  string
		errno float64
	}{
		{"missing", "./NotExitingFile.json", &os.PathError{Op: "open", Path: "./NotExitingFile.json", Err: syscall.ENOENT}, "ENOENT", -2},
		{"wrapped missing", "./NotExitingFile.json", fmt.Errorf("wrapper: %w", &os.PathError{Op: "open", Path: "./NotExitingFile.json", Err: syscall.ENOENT}), "ENOENT", -2},
		{"permission", "denied", &os.PathError{Op: "open", Path: "denied", Err: syscall.EACCES}, "EACCES", -float64(syscall.EACCES)},
		{"long", "long", &os.PathError{Op: "open", Path: "long", Err: syscall.ENAMETOOLONG}, "ENAMETOOLONG", -63},
		{"wrapped long", "long", fmt.Errorf("wrapper: %w", &os.PathError{Op: "open", Path: "long", Err: syscall.ENAMETOOLONG}), "ENAMETOOLONG", -63},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := MapReadError(tt.path, tt.err)
			if !Truthy(v) {
				t.Fatal("error not truthy")
			}
			o := v.Data.(*Object)
			for key, want := range map[string]any{"code": tt.code, "syscall": "open", "path": tt.path, "errno": tt.errno} {
				got, ok := o.Get(key)
				if !ok || got.Data != want {
					t.Fatalf("%s: got %#v, want %#v", key, got, want)
				}
			}
			keys := o.OwnKeys()
			if len(keys) != 4 {
				t.Fatalf("enumerable keys %v", keys)
			}
			for _, required := range []string{"syscall", "path", "code", "errno"} {
				found := false
				for _, key := range keys {
					if key == required {
						found = true
						break
					}
				}
				if !found {
					t.Fatalf("missing enumerable %s in %v", required, keys)
				}
			}
			message, _ := o.Get("message")
			if strings.Contains(message.Data.(string), "wrapper:") {
				t.Fatalf("wrapper in message: %v", message)
			}
		})
	}
}

func TestMapReadErrorBareErrno(t *testing.T) {
	v := MapReadError("unused", fmt.Errorf("wrapper: %w", syscall.EIO))
	o := v.Data.(*Object)
	num, ok := o.Get("errno")
	if !ok || num.Data != -float64(syscall.EIO) {
		t.Fatalf("errno %v", num)
	}
	code, ok := o.Get("code")
	if !ok || code.Data != "EIO" {
		t.Fatalf("code %v", code)
	}
	if _, ok := o.Get("path"); ok {
		t.Fatal("invented path")
	}
	if _, ok := o.Get("syscall"); ok {
		t.Fatal("invented syscall")
	}
	msg, _ := o.Get("message")
	if strings.Contains(msg.Data.(string), "wrapper:") {
		t.Fatalf("wrapper in message: %v", msg)
	}
}

func TestMapReadErrorSystemCall(t *testing.T) {
	v := MapReadError("unused", fmt.Errorf("wrapper: %w", &os.SyscallError{Syscall: "read", Err: syscall.EIO}))
	o := v.Data.(*Object)
	call, ok := o.Get("syscall")
	if !ok || call.Data != "read" {
		t.Fatalf("syscall: %v", call)
	}
	if _, ok := o.Get("path"); ok {
		t.Fatal("invented path")
	}
	msg, _ := o.Get("message")
	if strings.Contains(msg.Data.(string), "wrapper:") {
		t.Fatalf("wrapper in message: %v", msg)
	}
}

func TestMapReadError(t *testing.T) {
	path := "./NotExitingFile.json"
	missing := &os.PathError{Op: "open", Path: path, Err: syscall.ENOENT}
	for _, tc := range []struct {
		err  error
		code string
	}{{missing, "ENOENT"}, {fmt.Errorf("wrapper: %w", missing), "ENOENT"}, {&os.PathError{Op: "open", Path: path, Err: syscall.EACCES}, "EACCES"}} {
		v := MapReadError(path, tc.err)
		o := v.Data.(*Object)
		for k, want := range map[string]string{"code": tc.code, "syscall": "open", "path": path} {
			x, ok := o.Get(k)
			if !ok || x.Data != want {
				t.Fatal(k, x)
			}
		}
	}
}

func TestNewErrorValue(t *testing.T) {
	for _, kind := range []string{"Error", "SyntaxError"} {
		v := NewErrorValue(kind, "x")
		other := NewErrorValue(kind, "x")
		if !Truthy(v) || v.Data == other.Data {
			t.Fatal(v)
		}
		o := v.Data.(*Object)
		name, _ := o.Get("name")
		msg, _ := o.Get("message")
		if name.Data != kind || msg.Data != "x" || len(o.OwnKeys()) != 0 {
			t.Fatal(name, msg, o.OwnKeys())
		}
	}
	v := NewErrorValue("Error", "did not specify a path")
	msg, _ := v.Data.(*Object).Get("message")
	if msg.Data != "did not specify a path" {
		t.Fatal(msg)
	}
}
