package records

import (
	"testing"
	"theseus/license-checker/internal/jsvalue"
)

func TestInclude(t *testing.T) {
	ok, e := Include(jsvalue.Undefined(), "path")
	if !ok || e != nil {
		t.Fatal(ok, e)
	}
	o := jsvalue.NewObject()
	o.Set("path", jsvalue.Bool(false))
	ok, e = Include(jsvalue.ObjectValue(o), "path")
	if ok || e != nil {
		t.Fatal(ok, e)
	}
	_, e = Include(jsvalue.Null(), "repository")
	if e == nil || e.Error() != "TypeError: Cannot read properties of null (reading 'repository')" {
		t.Fatal(e)
	}
}
