package evidence

import (
	"reflect"
	"testing"
	"theseus/license-checker/internal/jsvalue"
)

func obj(k string, v jsvalue.Value) *jsvalue.Object { o := jsvalue.NewObject(); o.Set(k, v); return o }
func TestSelectManifestLicense(t *testing.T) {
	o := jsvalue.NewObject()
	o.Set("type", jsvalue.String("MIT"))
	o.Set("name", jsvalue.String("ISC"))
	for _, c := range []struct {
		p    *jsvalue.Object
		want jsvalue.Value
	}{{obj("license", jsvalue.String("http://example.com/dummy-license")), jsvalue.String("Custom: http://example.com/dummy-license")}, {obj("license", jsvalue.String("See License in MY-LICENSE.md")), jsvalue.String("Custom: MY-LICENSE.md")}, {obj("license", jsvalue.ObjectValue(o)), jsvalue.String("MIT")}, {obj("license", jsvalue.Array([]jsvalue.Value{jsvalue.String("raw spelling"), jsvalue.ObjectValue(obj("name", jsvalue.String("ISC"))), jsvalue.Number(3)})), jsvalue.Array([]jsvalue.Value{jsvalue.String("raw spelling"), jsvalue.String("ISC"), jsvalue.Undefined()})}, {obj("readme", jsvalue.String("A report uses MIT terms.")), jsvalue.String("MIT*")}} {
		got, e := SelectManifestLicense(c.p, jsvalue.String("UNKNOWN"))
		if e != nil || !reflect.DeepEqual(got, c.want) {
			t.Fatalf("got %#v err %v want %#v", got, e, c.want)
		}
	}
	_, e := SelectManifestLicense(obj("licenses", jsvalue.Array([]jsvalue.Value{jsvalue.Null()})), jsvalue.String("UNKNOWN"))
	if e == nil || e.Error() != "TypeError: Cannot read properties of null (reading 'type')" {
		t.Fatal(e)
	}
}
