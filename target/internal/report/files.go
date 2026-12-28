package report

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/localfs"
	"theseus/license-checker/internal/records"
)

type FileSystem interface {
	mkdirpFS
	Exists(string) bool
	ReadFile(string) ([]byte, error)
	WriteFile(string, []byte, os.FileMode) error
}
type Sink struct {
	FS             FileSystem
	Cwd            string
	Stdout, Stderr io.Writer
}

func (s Sink) fileSystem() FileSystem {
	if s.FS != nil {
		return s.FS
	}
	return localfs.OS{}
}
func (s Sink) AsFiles(rows *records.Set, dir string) error {
	fs := s.fileSystem()
	if e := mkdirpWith(fs, dir); e != nil {
		return e
	}
	for _, key := range rows.Keys() {
		row, _ := rows.Get(key)
		v, _ := row.Get("licenseFile")
		src := jsvalue.ToString(v)
		if v.Kind != jsvalue.StringKind || !jsvalue.Truthy(v) {
			if s.Stderr != nil {
				fmt.Fprintf(s.Stderr, "no license file found for: %s\n", key)
			}
			continue
		}
		if !filepath.IsAbs(src) {
			src = filepath.Join(s.Cwd, src)
		}
		if !fs.Exists(src) {
			if s.Stderr != nil {
				fmt.Fprintf(s.Stderr, "no license file found for: %s\n", key)
			}
			continue
		}
		data, e := fs.ReadFile(src)
		if e != nil {
			if errors.Is(e, syscall.EISDIR) {
				return fsError("read", "", e)
			}
			return fsError("open", src, e)
		}
		dest := filepath.Join(dir, key+"-LICENSE.txt")
		if e = mkdirpWith(fs, filepath.Dir(dest)); e != nil {
			return e
		}
		if e = fs.WriteFile(dest, data, 0666); e != nil {
			return fsError("open", dest, e)
		}
	}
	return nil
}
