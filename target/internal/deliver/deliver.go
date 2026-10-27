package deliver

import (
	"context"
	"io"
	"io/fs"

	"theseus.local/licensechecker/internal/diagnostic"
	"theseus.local/licensechecker/internal/nodepath"
	"theseus.local/licensechecker/model"
)

// FileSystem is the context-aware native IO subset delivery consumes. Implementations
// create directories with 0777 and files with 0666 before umask, without rollback.
type FileSystem interface {
	Stat(context.Context, string) (fs.FileInfo, error)
	ReadFile(context.Context, string) ([]byte, error)
	MkdirAll(context.Context, string) error
	WriteFile(context.Context, string, []byte) error
}

// Diagnostics owns warning formatting and stream routing.
type Diagnostics interface{ Emit(diagnostic.Event) error }

// Writer holds immutable invocation collaborators and a cwd snapshot. Relative
// reads use cwd, never the scan root. Calls retain completed/partial IO effects.
type Writer struct {
	fs          FileSystem
	stdout      io.Writer
	diagnostics Diagnostics
	cwd         string
}

// New constructs a Writer without filesystem or stream effects. cwd must be an
// absolute invocation snapshot; no ambient working-directory lookup is performed.
func New(fs FileSystem, stdout io.Writer, diagnostics Diagnostics, cwd string) *Writer {
	return &Writer{fs: fs, stdout: stdout, diagnostics: diagnostics, cwd: cwd}
}

func fault(ctx context.Context, operation, path string, err error) error {
	kind := "IO"
	if cause := ctx.Err(); cause != nil {
		kind = "Cancelled"
		err = cause
	}
	return &model.Fault{Kind: kind, Stage: "deliver", Operation: operation, Path: path, Cause: err}
}
func check(ctx context.Context, op, path string) error {
	if e := ctx.Err(); e != nil {
		return fault(ctx, op, path, e)
	}
	return nil
}
func (w *Writer) mkdir(ctx context.Context, p string) error {
	if e := check(ctx, "mkdir", p); e != nil {
		return e
	}
	if e := w.fs.MkdirAll(ctx, p); e != nil {
		return fault(ctx, "mkdir", p, e)
	}
	return nil
}
func (w *Writer) write(ctx context.Context, p string, b []byte) error {
	if e := check(ctx, "write", p); e != nil {
		return e
	}
	if e := w.fs.WriteFile(ctx, p, b); e != nil {
		return fault(ctx, "write", p, e)
	}
	return check(ctx, "write", p)
}
func (w *Writer) path(p string) string { return nodepath.Resolve(w.cwd, p) }

// Deliver selects Files, then Out, then stdout by raw JavaScript truthiness.
// The caller must finish rendering (including key mutation) before calling it.
// Files never inspects Out; files preserve raw formatted bytes, stdout adds one LF.
func (w *Writer) Deliver(ctx context.Context, formatted string, records *model.Object, o DeliveryOptions) error {
	if e := check(ctx, "deliver", ""); e != nil {
		return e
	}
	if model.Truthy(o.Files) {
		p, e := destination(o.Files)
		if e != nil {
			return e
		}
		return w.AsFiles(ctx, records, p)
	}
	if model.Truthy(o.Out) {
		p, e := destination(o.Out)
		if e != nil {
			return e
		}
		p = w.path(p)
		if e = w.mkdir(ctx, nodepath.Dirname(p)); e != nil {
			return e
		}
		return w.write(ctx, p, []byte(formatted))
	}
	if w.stdout == nil {
		return fault(ctx, "write", "stdout", io.ErrClosedPipe)
	}
	b := formatted + "\n"
	n, e := io.WriteString(w.stdout, b)
	if e == nil && n != len(b) {
		e = io.ErrShortWrite
	}
	if e != nil {
		return fault(ctx, "write", "stdout", e)
	}
	return check(ctx, "write", "stdout")
}
func destination(v model.Value) (string, error) {
	if v.Kind() != model.StringKind {
		return "", &model.Fault{Kind: "Type", Stage: "deliver", Operation: "path", Message: "path must be a string"}
	}
	return v.String(), nil
}
