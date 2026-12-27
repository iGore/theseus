package delivery

import (
	"errors"
	"os"
	"syscall"

	"theseus/license-checker/internal/jsvalue"
)

func FormatSinkError(err error) string {
	if err == nil {
		return ""
	}
	var pe *os.PathError
	if !errors.As(err, &pe) {
		return "Error: " + err.Error()
	}
	name, description := "", ""
	for _, v := range []struct {
		errno      syscall.Errno
		name, text string
	}{
		{syscall.EEXIST, "EEXIST", "file already exists"},
		{syscall.EISDIR, "EISDIR", "illegal operation on a directory"},
		{syscall.EACCES, "EACCES", "permission denied"},
		{syscall.ENOENT, "ENOENT", "no such file or directory"},
		{syscall.ENOTDIR, "ENOTDIR", "not a directory"},
		{syscall.EPERM, "EPERM", "operation not permitted"},
		{syscall.ENOSPC, "ENOSPC", "no space left on device"},
		{syscall.EROFS, "EROFS", "read-only file system"},
		{syscall.ENAMETOOLONG, "ENAMETOOLONG", "name too long"},
	} {
		if errors.Is(pe.Err, v.errno) {
			name, description = v.name, v.text
			break
		}
	}
	if name == "" {
		description = pe.Err.Error()
		var errno syscall.Errno
		if errors.As(pe.Err, &errno) {
			name = jsvalue.ErrnoName(errno)
			if name != "" {
				description = name + ": " + errno.Error()
			}
		}
	} else {
		description = name + ": " + description
	}
	result := "Error: " + description + ", " + pe.Op
	if pe.Path != "" {
		result += " '" + pe.Path + "'"
	}
	return result
}
