package delivery

import (
	"io"
	"theseus/license-checker/internal/ansi"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

type Delivery struct {
	fs             SinkFS
	stdout, stderr io.Writer
	styler         ansi.Capability
	cwd            string
}

func (d *Delivery) Deliver(table *records.Table, report string, files, out jsvalue.Value) error {
	if jsvalue.Truthy(files) {
		return AsFiles(d.fs, d.stderr, d.cwd, jsvalue.ToString(files), table)
	}
	if jsvalue.Truthy(out) {
		return WriteReport(d.fs, d.cwd, jsvalue.ToString(out), report)
	}
	return DeliverRoot(d.stdout, report)
}

func (d *Delivery) Prepare(callbackErr error, table *records.Table, color, out, csv, json, markdown jsvalue.Value) *records.Table {
	PresentCallbackError(d.stderr, callbackErr)
	if ShouldColorizeOutput(color, out, csv, json, markdown) {
		RekeyRecords(table, d.styler)
	}
	return table
}

func New(fs SinkFS, stdout, stderr io.Writer, styler ansi.Capability, cwd string) *Delivery {
	return &Delivery{fs: fs, stdout: stdout, stderr: stderr, styler: styler, cwd: cwd}
}
