package licensechecker

import (
	"io"
	"theseus.local/licensechecker/internal/render"
	"theseus.local/licensechecker/model"
)

// AsTree renders supplied ordered records without CLI defaults or key mutation.
func AsTree(records *model.Object) (string, error) { return render.AsTree(records) }

// AsSummary groups supplied licenses with ordinary-object semantics.
func AsSummary(records *model.Object) (string, error) { return render.AsSummary(records) }

// AsCSV preserves format inclusion keys and literal unescaped field coercion.
func AsCSV(records *model.Object, format, prefix model.Value) (string, error) {
	return render.AsCSV(records, format, prefix)
}

// AsMarkdown renders the helper template, without a CLI terminal LF.
func AsMarkdown(records *model.Object, format model.Value) (string, error) {
	return render.AsMarkdown(records, format)
}

// Print writes the tree helper plus exactly one console LF. Short writes fail.
func Print(w io.Writer, records *model.Object) error {
	s, e := AsTree(records)
	if e != nil {
		return e
	}
	s += "\n"
	n, e := io.WriteString(w, s)
	if e == nil && n != len(s) {
		e = io.ErrShortWrite
	}
	return e
}

// AsTree renders ordered records without CLI mutation or defaults.
func (c *Checker) AsTree(records *model.Object) (string, error) { return c.renderer.AsTree(records) }

// AsSummary groups supplied licenses without scanning or classification.
func (c *Checker) AsSummary(records *model.Object) (string, error) {
	return c.renderer.AsSummary(records)
}

// AsCSV renders literal custom or default columns without a terminal LF.
func (c *Checker) AsCSV(records *model.Object, format, prefix model.Value) (string, error) {
	return c.renderer.AsCSV(records, format, prefix)
}

// AsMarkdown renders the helper template without a terminal LF.
func (c *Checker) AsMarkdown(records *model.Object, format model.Value) (string, error) {
	return c.renderer.AsMarkdown(records, format)
}

// Print writes the tree helper and exactly one console LF to the supplied sink.
func (c *Checker) Print(w io.Writer, records *model.Object) error {
	s, err := c.AsTree(records)
	if err != nil {
		return err
	}
	s += "\n"
	n, err := io.WriteString(w, s)
	if err == nil && n != len(s) {
		return io.ErrShortWrite
	}
	return err
}
