package delivery

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"theseus/license-checker/internal/ansi"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
	"theseus/license-checker/internal/report"
)

func TestDeliveryComposition(t *testing.T) {
	root := t.TempDir()
	var stdout, stderr bytes.Buffer
	v := jsvalue.NewValue
	d := New(OSSinkFS{}, &stdout, &stderr, ansi.Capability{Enabled: true, Level: 1}, root)
	table := d.Prepare(errors.New("No packages found in this path.."), records.NewTable(), v(false), v(""), v(false), v(true), v(false))
	text, err := report.NewRenderer().Render(table, report.RenderOptions{JSON: true})
	if err == nil {
		err = d.Deliver(table, text, v(""), v(""))
	}
	if err != nil || stdout.String() != "{}\n\n" || stderr.String() != "Found error\nError: No packages found in this path..\n" {
		t.Fatal(err, stdout.String(), stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	export := filepath.Join(root, "export")
	table = &records.Table{Records: []records.Record{{ID: "x", Fields: []records.Field{{Key: "hasOwnProperty", Value: "shadow"}}}}}
	table = d.Prepare(nil, table, v(false), v(""), v(false), v(false), v(false))
	text, err = report.NewRenderer().Render(table, report.RenderOptions{})
	if err == nil {
		err = d.Deliver(table, text, v(export), v(""))
	}
	if err == nil || err.Error() != "TypeError: obj.hasOwnProperty is not a function" || stdout.Len() != 0 {
		t.Fatal(err, stdout.String())
	}
	if _, err := os.Stat(export); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	table = &records.Table{Records: []records.Record{{ID: "alpha@1", Fields: []records.Field{{Key: "licenses", Value: "MIT"}}}}}
	path := filepath.Join(export, "report")
	table = d.Prepare(nil, table, v(true), v(path), v(false), v(false), v(false))
	text, err = report.NewRenderer().Render(table, report.RenderOptions{})
	if err == nil {
		err = d.Deliver(table, text, v(export), v(path))
	}
	if err != nil || table.Records[0].ID != "alpha@1" || stderr.String() != "no license file found for: alpha@1\n" {
		t.Fatal(err, table, stderr.String())
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}
