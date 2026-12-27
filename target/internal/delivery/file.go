package delivery

import (
	"os"
	"path/filepath"
)

func WriteReportFile(path string, report string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	return WriteReport(OSSinkFS{}, cwd, path, report)
}

func WriteReport(fs SinkFS, cwd, path, report string) error {
	if err := Mkdirp(fs, cwd, filepath.Dir(path)); err != nil {
		return err
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(cwd, path)
	}
	return fs.WriteFile(path, []byte(report), 0666)
}
