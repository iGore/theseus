package delivery

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func WarnMissingLicense(w io.Writer, moduleName string) {
	_, _ = io.WriteString(w, "no license file found for: "+moduleName+"\n")
}

func CopyLicense(fs SinkFS, stderr io.Writer, cwd, files string, record records.Record) error {
	source := jsvalue.Undefined
	for _, f := range record.Fields {
		if f.Key == "licenseFile" {
			source = jsvalue.NewValue(f.Value)
			break
		}
	}
	if !jsvalue.Truthy(source) {
		WarnMissingLicense(stderr, record.ID)
		return nil
	}
	original := jsvalue.ToString(source)
	path := original
	if !filepath.IsAbs(path) {
		path = filepath.Join(cwd, path)
	}
	if _, err := fs.Stat(path); err != nil {
		WarnMissingLicense(stderr, record.ID)
		return nil
	}
	data, err := fs.ReadFile(path)
	if err != nil {
		var pe *os.PathError
		if errors.As(err, &pe) {
			p := original
			if pe.Op == "read" && errors.Is(err, syscall.EISDIR) {
				p = ""
			}
			return &os.PathError{Op: pe.Op, Path: p, Err: pe.Err}
		}
		return err
	}
	target := filepath.Join(files, record.ID+"-LICENSE.txt")
	if err := Mkdirp(fs, cwd, filepath.Dir(target)); err != nil {
		return err
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(cwd, target)
	}
	return fs.WriteFile(target, data, 0666)
}

func AsFiles(fs SinkFS, stderr io.Writer, cwd, files string, table *records.Table) error {
	if err := Mkdirp(fs, cwd, files); err != nil {
		return err
	}
	o := jsvalue.NewObject()
	for _, r := range table.Records {
		o.DefineOwn(r.ID, jsvalue.NewValue(r))
	}
	for _, key := range o.OwnKeys() {
		v, _ := o.Get(key)
		if err := CopyLicense(fs, stderr, cwd, files, v.Data.(records.Record)); err != nil {
			return err
		}
	}
	return nil
}
