package layout

import (
	"errors"
	"fmt"
	"os"
	"syscall"
	"theseus/license-checker/internal/jsvalue"
)

func ReadErrorValue(err error, path string) jsvalue.Value {
	op := "open"
	var pe *os.PathError
	if errors.As(err, &pe) {
		op = pe.Op
		path = pe.Path
	}
	code, desc, num := "UNKNOWN", err.Error(), 0.0
	switch {
	case errors.Is(err, syscall.ENOENT):
		code, desc, num = "ENOENT", "no such file or directory", -2
	case errors.Is(err, syscall.EACCES):
		code, desc, num = "EACCES", "permission denied", -13
	case errors.Is(err, syscall.EISDIR):
		code, desc, num = "EISDIR", "illegal operation on a directory", -21
	case errors.Is(err, syscall.ENOTDIR):
		code, desc, num = "ENOTDIR", "not a directory", -20
	case errors.Is(err, syscall.EPERM):
		code, desc, num = "EPERM", "operation not permitted", -1
	}
	v := jsvalue.NewError(fmt.Sprintf("%s: %s, %s '%s'", code, desc, op, path))
	v.Object.Set("errno", jsvalue.Number(num))
	v.Object.Set("code", jsvalue.String(code))
	v.Object.Set("syscall", jsvalue.String(op))
	v.Object.Set("path", jsvalue.String(path))
	return v
}

type Loader struct{ ReadFile func(string) ([]byte, error) }

func (l Loader) ParseJSON(path jsvalue.Value) jsvalue.Value {
	if path.Kind != jsvalue.StringKind {
		return jsvalue.NewError("did not specify a path")
	}
	data, err := l.ReadFile(path.Text)
	if err != nil {
		return ReadErrorValue(err, path.Text)
	}
	return jsvalue.ParseJSON(data)
}
func (l Loader) Apply(path, existing jsvalue.Value) jsvalue.Value {
	if jsvalue.Truthy(path) {
		return l.ParseJSON(path)
	}
	return existing
}
