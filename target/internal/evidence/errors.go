package evidence

import (
	"errors"
	"fmt"
	"syscall"
)

type FatalError struct {
	Message string
	Cause   error
}

func (e *FatalError) Error() string { return e.Message }
func (e *FatalError) Unwrap() error { return e.Cause }
func FSFailure(op, path string, err error) error {
	code, desc := "UNKNOWN", err.Error()
	switch {
	case errors.Is(err, syscall.EACCES):
		code, desc = "EACCES", "permission denied"
	case errors.Is(err, syscall.ENOENT):
		code, desc = "ENOENT", "no such file or directory"
	case errors.Is(err, syscall.EISDIR):
		code, desc = "EISDIR", "illegal operation on a directory"
	case errors.Is(err, syscall.ENOTDIR):
		code, desc = "ENOTDIR", "not a directory"
	}
	msg := fmt.Sprintf("Error: %s: %s, %s", code, desc, op)
	if path != "" {
		msg += " '" + path + "'"
	}
	return &FatalError{Message: msg, Cause: err}
}
func TypeFailure(message string) error { return &FatalError{Message: "TypeError: " + message} }
