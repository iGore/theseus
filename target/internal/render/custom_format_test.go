package render

import (
	"strings"
	"testing"
	"theseus.local/licensechecker/model"
)

func TestErrorFormatAndArbitraryOwnFields(t *testing.T) {
	r := model.NewObject()
	record := model.NewObject()
	record.Set("repository", model.Null())
	record.Set("1", model.Bool(false))
	record.Set("x", model.String("quote\"\nline"))
	r.Set("pkg", model.ObjectValue(record))
	format := model.ErrorValue("not terminal")
	format.Error().Properties.Set("x", model.Bool(false))
	format.Error().Properties.Set("1", model.Bool(false))
	s, e := AsCSV(r, format, model.Number(0))
	if e != nil || s != "\"module name\",\"1\",\"x\"\n\"pkg\",\"false\",\"quote\"\nline\"" {
		t.Fatalf("%q %v", s, e)
	}
	s, e = AsMarkdown(r, format)
	if e != nil || s != " - **[pkg](null)**\n    - 1: false\n    - x: quote\"\nline" {
		t.Fatalf("%q %v", s, e)
	}
	s, e = EncodeJSON(format, "")
	if e != nil || s != "{\"1\":false,\"x\":false}" || strings.Contains(s, "not terminal") {
		t.Fatalf("%q %v", s, e)
	}
	// A field access on a null module is a typed failure, not an empty row.
	r.Set("bad", model.Null())
	if _, e = AsCSV(r, model.Undefined(), model.Undefined()); e == nil {
		t.Fatal("null record silently accepted")
	}
	if _, e = AsMarkdown(r, model.Undefined()); e == nil {
		t.Fatal("null record silently accepted")
	}
}
