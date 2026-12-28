package npmmanifest

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"theseus/license-checker/internal/jsvalue"
)

type Reader struct{ ReadFile func(string) ([]byte, error) }

func (r *Reader) Read(file string) (*jsvalue.Object, error) {
	readFile := r.ReadFile
	if readFile == nil {
		readFile = os.ReadFile
	}
	raw, err := readFile(file)
	var v jsvalue.Value
	if err != nil {
		if !os.IsNotExist(err) || filepath.Base(file) == "index.js" {
			return nil, err
		}
		if st, e := os.Stat(filepath.Dir(file)); e == nil && !st.IsDir() {
			return nil, &os.PathError{Op: "open", Path: file, Err: syscall.ENOTDIR}
		}
		fallback, e := readFile(filepath.Join(filepath.Dir(file), "index.js"))
		if e != nil {
			return nil, err
		}
		v, e = ParseEmbedded(fallback)
		if e != nil || !jsvalue.Truthy(v) {
			return nil, err
		}
	} else {
		var e error
		v, e = ParseDocument(raw, file)
		if e != nil {
			original := e
			v, e = ParseEmbedded(raw)
			if e != nil || !jsvalue.Truthy(v) {
				return nil, original
			}
		}
	}
	if v.Kind != jsvalue.ObjectKind {
		return nil, fmt.Errorf("invalid manifest object")
	}
	if e := ReadExtras(filepath.Dir(file), v.Object); e != nil {
		return nil, e
	}
	if e := Normalize(v.Object); e != nil {
		return nil, e
	}
	return v.Object, nil
}
