package npmmanifest

import (
	"testing"
	"theseus/license-checker/internal/jsvalue"
)

func TestNormalize(t *testing.T) {
	o := jsvalue.NewObject()
	o.Set("name", jsvalue.String("desk"))
	o.Set("version", jsvalue.String("v1.0.0"))
	o.Set("license", jsvalue.String("Apache"))
	if e := Normalize(o); e != nil {
		t.Fatal(e)
	}
	for k, w := range map[string]string{"name": "desk", "version": "1.0.0", "license": "Apache", "_id": "desk@1.0.0"} {
		v, _ := o.Get(k)
		if v.Text != w {
			t.Fatalf("%s: %v", k, v)
		}
	}
}
