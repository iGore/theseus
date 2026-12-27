package customfmt

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"theseus/license-checker/internal/jsvalue"
)

func TestLoadFormat(t *testing.T) {
	p := filepath.Join(t.TempDir(), "format.json")
	if err := os.WriteFile(p, []byte("{\"description\":\"n/a\",\"audit\":\"unset\",\"licenseModified\":\"no\",\"publisher\":false}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	o, err := LoadFormat(p)
	if err != nil {
		t.Fatal(err)
	}
	if got := o.OwnKeys(); !reflect.DeepEqual(got, []string{"description", "audit", "licenseModified", "publisher"}) {
		t.Fatal(got)
	}
	for _, tt := range []struct {
		k string
		v any
	}{{"description", "n/a"}, {"audit", "unset"}, {"licenseModified", "no"}, {"publisher", false}} {
		v, _ := o.Get(tt.k)
		if v != jsvalue.NewValue(tt.v) {
			t.Fatalf("%s %v", tt.k, v)
		}
	}
	if _, err := LoadFormat(p + "missing"); err == nil {
		t.Fatal("missing file")
	}
}
