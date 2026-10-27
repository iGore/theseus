package integration

import (
	"strings"
	"testing"
	"theseus.local/licensechecker/internal/customformat"
	"theseus.local/licensechecker/internal/render"
	"theseus.local/licensechecker/internal/style"
	"theseus.local/licensechecker/model"
)

type renderingConfigReader struct{ data string }

func (r renderingConfigReader) ReadFile(string) ([]byte, error) { return []byte(r.data), nil }

// This is the loaded-format/shared-style consumer seam, not CLI/scanner or
// actual delivery evidence. F001 owns the pending executable lifecycle tests.
func TestRenderingLoadedFormatAndSharedStyle(t *testing.T) {
	options := model.NewObject()
	options.Set("customPath", model.String("format.json"))
	options.Set("customFormat", model.String("stale"))
	loaded := customformat.New(renderingConfigReader{`{"name":false}`}).Replace(options)
	if !model.StrictEqual(loaded, options.Get("customFormat")) {
		t.Fatal("effective format not propagated")
	}
	records := model.NewObject()
	fields := model.NewObject()
	fields.Set("name", model.String("name"))
	records.Set("pkg@1", model.ObjectValue(fields))
	styler := style.New(style.Profile{Enabled: true, Level: 1})
	got, e := render.New(styler).Format(records, render.RenderOptions{CSV: model.Bool(true), Color: model.Bool(true), CustomFormat: loaded})
	if e != nil || got != "\"module name\",\"name\"\n\"pkg@1\",\"name\"" {
		t.Fatalf("%q %v", got, e)
	}
	// Rendering reuses already-styled upstream sentinels; Out disables only key
	// mutation, not style preservation. No derivation is asserted by this test.
	fields.Set("licenses", model.String(styler.BoldRed("UNKNOWN")))
	got, e = render.New(styler).Format(records, render.RenderOptions{JSON: model.Bool(true), Out: model.String("out"), Color: model.Bool(true)})
	if e != nil || !strings.Contains(got, `\u001b[31mUNKNOWN`) {
		t.Fatalf("%q %v", got, e)
	}
	// A caller must refresh after loading error-as-value too; empty enumerable
	// error fields select the default helper rather than a schema rejection.
	bad := customformat.New(renderingConfigReader{`not JSON`}).Load(model.String("bad"))
	if bad.Kind() != model.ErrorKind {
		t.Fatal("expected error data")
	}
	if _, e = render.AsCSV(records, bad, model.Undefined()); e != nil {
		t.Fatal(e)
	}
}
