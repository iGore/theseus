package evidence

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"theseus/license-checker/internal/jsvalue"
)

type FS interface {
	Exists(string) bool
	ReadFile(string) ([]byte, error)
	ReadDir(string) ([]string, error)
	Lstat(string) (os.FileInfo, error)
}

func readFailure(path string, err error) error {
	if errors.Is(err, syscall.EISDIR) {
		return FSFailure("read", "", err)
	}
	return FSFailure("open", path, err)
}
func ReloadREADME(fs FS, pkg *jsvalue.Object) error {
	path, _ := pkg.Get("path")
	if !jsvalue.Truthy(path) {
		return nil
	}
	readme, _ := pkg.Get("readme")
	if jsvalue.Truthy(readme) {
		if readme.Kind != jsvalue.StringKind {
			return TypeFailure("json.readme.toLowerCase is not a function")
		}
		if !strings.Contains(strings.ToLower(readme.Text), "no readme data found") {
			return nil
		}
	}
	file := filepath.Join(jsvalue.ToString(path), "README.md")
	if !fs.Exists(file) {
		return nil
	}
	b, e := fs.ReadFile(file)
	if e != nil {
		return readFailure(file, e)
	}
	pkg.Set("readme", jsvalue.String(string(b)))
	return nil
}
