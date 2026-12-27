package jsvalue

import (
	"errors"
	"os"
	"syscall"
)

func MapReadError(path string, err error) Value {
	v := NewErrorValue("Error", err.Error())
	o := v.Data.(*Object)
	var pe *os.PathError
	if errors.As(err, &pe) {
		o.Set("syscall", NewValue(pe.Op))
		o.Set("path", NewValue(path))
	} else {
		var se *os.SyscallError
		if errors.As(err, &se) {
			o.Set("syscall", NewValue(se.Syscall))
			o.SetHidden("message", NewValue(se.Error()))
		}
	}
	var errno syscall.Errno
	if errors.As(err, &errno) {
		if code := errnoName(errno); code != "" {
			o.Set("code", NewValue(code))
		}
		o.Set("errno", NewValue(-float64(errno)))
		if pe == nil {
			var se *os.SyscallError
			if !errors.As(err, &se) {
				o.SetHidden("message", NewValue(errno.Error()))
			}
		}
	}
	if pe != nil {
		o.SetHidden("message", NewValue(pe.Error()))
	}
	return v
}

func NewErrorValue(kind, message string) Value {
	o := NewObject()
	o.SetHidden("name", NewValue(kind))
	o.SetHidden("message", NewValue(message))
	return NewValue(o)
}
