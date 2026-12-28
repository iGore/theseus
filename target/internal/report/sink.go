package report

import (
	"fmt"
	"path/filepath"
	"theseus/license-checker/internal/records"
)

func (s Sink) WriteReport(path, text string) error {
	fs := s.fileSystem()
	if err := mkdirpWith(fs, filepath.Dir(path)); err != nil {
		return err
	}
	if err := fs.WriteFile(path, []byte(text), 0666); err != nil {
		return fsError("open", path, err)
	}
	return nil
}

func (s Sink) Emit(rows *records.Set, text string, opts Options) error {
	if opts.Files != "" {
		return s.AsFiles(rows, opts.Files)
	}
	if opts.Out != "" {
		return s.WriteReport(opts.Out, text)
	}
	_, err := fmt.Fprintln(s.Stdout, text)
	return err
}
