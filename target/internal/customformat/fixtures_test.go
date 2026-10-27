package customformat

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"theseus.local/licensechecker/model"
)

// These immutable source-derived configurations test the actual projection
// stage only. They do NOT stand in for the pending full Derive/Scan acceptance.
func TestSourceDerivedProjectionStages(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "../../../specs/fixtures/source-derived/cases")
	read := func(t *testing.T, name string) model.Value {
		t.Helper()
		b, e := os.ReadFile(filepath.Join(root, name))
		if e != nil {
			t.Fatal(e)
		}
		return decode(t, string(b))
	}
	for _, tt := range []struct{ id, key, want string }{
		{"P-006", "private", "yes"},
		{"P-008", "publisher", "Projected Publisher"},
		{"P-010", "licenseFile", "projected-file"},
		{"P-011", "licenseText", "projected-text"},
	} {
		t.Run(tt.id, func(t *testing.T) {
			node := read(t, tt.id+"/normalized-node.json").Object()
			options := read(t, tt.id+"/options.json").Object()
			format := options.Get("customFormat")
			if p := options.Get("customPath"); model.Truthy(p) {
				format = read(t, tt.id+"/custom-format.json")
			}
			// The current record is deliberately a projection seam input, not
			// a fabricated substitute for the metadata-producing deriver.
			r := model.NewObject()
			r.Set(tt.key, model.String("prior-stage"))
			if e := (Projector{}).Project(format, node, r); e != nil {
				t.Fatal(e)
			}
			if r.Get(tt.key).String() != tt.want {
				t.Fatalf("%s got %q want %q", tt.key, r.Get(tt.key).String(), tt.want)
			}
		})
	}
}

func TestRealFileLoaderAndCustomFalseProjection(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	path := filepath.Join(filepath.Dir(file), "../../../specs/fixtures/source-derived/cases/M-custom-false/custom-format.json")
	o := model.NewObject()
	o.Set("customPath", model.String(path))
	o.Set("customFormat", decode(t, `{"description":"direct"}`))
	format := New(readerFunc(os.ReadFile)).Replace(o)
	if !model.StrictEqual(format, o.Get("customFormat")) {
		t.Fatal("effective format not replaced")
	}
	node := model.NewObject()
	node.Set("name", model.String("alpha"))
	node.Set("version", model.String("1.0.0"))
	node.Set("license", model.String("MIT"))
	r := model.NewObject()
	r.Set("licenses", model.String("UNKNOWN"))
	if e := (Projector{}).Project(format, node, r); e != nil {
		t.Fatal(e)
	}
	if r.Get("description").String() != "fallback" || r.Get("licenses").String() != "UNKNOWN" {
		t.Fatal("strict false/projection stage")
	}
	if _, ok := r.Lookup("repository"); ok {
		t.Fatal("false repository inserted")
	}
	// Full fixture equality requires the real later metadata/finalization stages;
	// no assertion here relabels the initialized UNKNOWN as derived MIT.
}
