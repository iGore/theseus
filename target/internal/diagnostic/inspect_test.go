package diagnostic

import (
	"bytes"
	"io/fs"
	"strings"
	"testing"
	"theseus.local/licensechecker/model"
)

type detailedError struct{}

func (detailedError) Error() string { return "resolver message\nsecond line" }
func (detailedError) DiagnosticProperties() *model.Object {
	o := model.NewObject()
	o.Set("code", model.String("ENOENT"))
	return o
}
func (detailedError) DiagnosticHidden() *model.Object {
	o := model.NewObject()
	o.Set("hiddenDetail", model.String("private"))
	return o
}

func TestInspectionFields(t *testing.T) {
	err := &model.Fault{Kind: "IO", Stage: "delivery", Operation: "copy", Path: "/dest", Message: "failed", Cause: &fs.PathError{Op: "open", Path: "/input", Err: detailedError{}}}
	var b bytes.Buffer
	l := New(ConfigFrom(model.Environment{Stderr: &b}, nil))
	if e := l.InspectError(err); e != nil {
		t.Fatal(e)
	}
	for _, s := range []string{"IO", "delivery", "copy", "/dest", "/input", "resolver message\n", "second line", "ENOENT"} {
		if !strings.Contains(b.String(), s) {
			t.Fatalf("missing %q in %q", s, b.String())
		}
	}
	if strings.Contains(b.String(), "Found error") || strings.Contains(b.String(), "hiddenDetail") || !strings.HasSuffix(b.String(), "\n") {
		t.Fatal("fatal prefix/hidden/LF")
	}
	i := defaultInspection()
	i.hidden = true
	if !strings.Contains(inspectError(detailedError{}, i), "hiddenDetail") {
		t.Fatal("hidden property lost")
	}
}

func TestInspectionCyclesAndDepth(t *testing.T) {
	o := model.NewObject()
	o.Set("self", model.ObjectValue(o))
	i := defaultInspection()
	if !strings.Contains(i.value(model.ObjectValue(o), 2), "[Circular]") {
		t.Fatal("cycle")
	}
	a := model.NewArray()
	a.Elements = append(a.Elements, model.ArrayValue(a))
	if !strings.Contains(i.value(model.ArrayValue(a), 2), "[Circular]") {
		t.Fatal("array cycle")
	}
	e := model.ErrorValue("available message")
	e.Error().Properties.Set("code", model.String("EFAIL"))
	if s := i.value(e, 2); !strings.Contains(s, "EFAIL") || !strings.Contains(s, "available message") {
		t.Fatal(s)
	}
	l := New(ConfigFrom(model.Environment{Env: map[string]string{"DEBUG_DEPTH": "null"}}, nil))
	deep := model.NewObject()
	current := deep
	for range 200 {
		next := model.NewObject()
		current.Set("child", model.ObjectValue(next))
		current = next
	}
	current.Set("end", model.Bool(true))
	if !strings.Contains(l.inspection(false).value(model.ObjectValue(deep), 2), "end") {
		t.Fatal("unrequested depth cap")
	}
}
