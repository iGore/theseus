package npmmanifest

import (
	"testing"
	"theseus/license-checker/internal/jsvalue"
)

func TestParseDocument(t *testing.T) {
	_, err := ParseDocument(nil, "/audit/desk/package.json")
	e, ok := err.(*DocumentError)
	if !ok || e.Code != "EJSONPARSE" || e.File != "/audit/desk/package.json" || e.Error() != "Failed to parse json\nUnexpected end of JSON input while parsing empty string" {
		t.Fatal(err)
	}
	v, err := ParseDocument([]byte("\xef\xbb\xbf{}"), "x")
	if err != nil || v.Kind != jsvalue.ObjectKind || len(v.Object.Keys()) != 0 {
		t.Fatal(v, err)
	}
}
func TestParseEmbedded(t *testing.T) {
	v, e := ParseEmbedded([]byte("/**package\n{\"name\":\"x\"}\n**/"))
	if e != nil {
		t.Fatal(e)
	}
	name, _ := v.Object.Get("name")
	if name.Text != "x" {
		t.Fatal(v)
	}
	if _, e = ParseEmbedded(nil); e == nil {
		t.Fatal("expected error")
	}
}
