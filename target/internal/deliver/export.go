package deliver

import (
	"context"
	"io"

	"theseus.local/licensechecker/internal/diagnostic"
	"theseus.local/licensechecker/internal/nodepath"
	"theseus.local/licensechecker/model"
)

// AsFiles exports original license bytes sequentially without rendering, scanning,
// or synthesizing text. Keys remain unsanitized, including scoped names and '..'.
// Missing/stat-failed sources warn and continue; all other IO failures are terminal.
func (w *Writer) AsFiles(ctx context.Context, records *model.Object, outDir string) error {
	dir := w.path(outDir)
	if e := w.mkdir(ctx, dir); e != nil {
		return e
	}
	if e := check(ctx, "keys", dir); e != nil {
		return e
	}
	if records == nil {
		return nil
	}
	for _, key := range records.Keys() {
		if e := check(ctx, "record", key); e != nil {
			return e
		}
		source, e := model.Property(records.Get(key), "licenseFile")
		if e != nil {
			return &model.Fault{Kind: "Type", Stage: "deliver", Operation: "licenseFile", Path: key, Cause: e}
		}
		exists := false
		var path string
		if model.Truthy(source) {
			// existsSync returns false for unsupported path values as well as stat errors.
			if source.Kind() == model.StringKind {
				path = w.path(source.String())
				if e = check(ctx, "stat", path); e != nil {
					return e
				}
				_, e = w.fs.Stat(ctx, path)
				if ce := check(ctx, "stat", path); ce != nil {
					return ce
				}
				exists = e == nil
			}
		}
		if !exists {
			if e = check(ctx, "warn", key); e != nil {
				return e
			}
			if w.diagnostics == nil {
				return fault(ctx, "warn", key, io.ErrClosedPipe)
			}
			if e = w.diagnostics.Emit(diagnostic.Event{Kind: diagnostic.MissingExport, Package: model.String(key)}); e != nil {
				return e
			}
			continue
		}
		if e = check(ctx, "read", path); e != nil {
			return e
		}
		data, e := w.fs.ReadFile(ctx, path)
		if e != nil {
			return fault(ctx, "read", path, e)
		}
		target := w.path(nodepath.Join(outDir, key+"-LICENSE.txt"))
		if e = w.mkdir(ctx, nodepath.Dirname(target)); e != nil {
			return e
		}
		if e = w.write(ctx, target, data); e != nil {
			return e
		}
	}
	return check(ctx, "export", dir)
}
