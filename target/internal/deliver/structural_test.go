package deliver

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"theseus.local/licensechecker/model"
)

func TestExactOperationOrderAndLaterParentFailure(t *testing.T) {
	s := new(spyFS)
	r := model.NewObject()
	r.Set("a", record(model.String("source")))
	w := New(s, io.Discard, new(sink), "/one")
	if e := w.AsFiles(context.Background(), r, "L"); e != nil {
		t.Fatal(e)
	}
	want := []string{"mkdir:/one/L", "stat:/one/source", "read:/one/source", "mkdir:/one/L", "write:/one/L/a-LICENSE.txt"}
	if !reflect.DeepEqual(s.trace, want) {
		t.Fatal(s.trace)
	}
	cause := errors.New("later mkdir")
	s = &spyFS{fail: "mkdir:/cwd/L/@scope", cause: cause}
	r = model.NewObject()
	r.Set("a", record(model.String("a")))
	r.Set("@scope/b", record(model.String("b")))
	r.Set("c", record(model.String("c")))
	e := New(s, io.Discard, new(sink), "/cwd").AsFiles(context.Background(), r, "L")
	if !errors.Is(e, cause) {
		t.Fatal(e)
	}
	want = []string{"mkdir:/cwd/L", "stat:/cwd/a", "read:/cwd/a", "mkdir:/cwd/L", "write:/cwd/L/a-LICENSE.txt", "stat:/cwd/b", "read:/cwd/b", "mkdir:/cwd/L/@scope"}
	if !reflect.DeepEqual(s.trace, want) || string(s.stored["/cwd/L/a-LICENSE.txt"]) != "bytes" {
		t.Fatal(s.trace)
	}
	// Separate writers resolve the same relative input against independent cwd.
	s = new(spyFS)
	for _, cwd := range []string{"/first", "/second"} {
		if e := New(s, io.Discard, new(sink), cwd).AsFiles(context.Background(), model.NewObject(), "L"); e != nil {
			t.Fatal(e)
		}
	}
	if !reflect.DeepEqual(s.trace, []string{"mkdir:/first/L", "mkdir:/second/L"}) {
		t.Fatal(s.trace)
	}
}

func TestMissingValuesContinueAndNoFallback(t *testing.T) {
	w, stdout, stderr, root := setup(t)
	r := model.NewObject()
	for _, k := range []string{"absent", "null", "false", "zero", "empty", "unsupported"} {
		v := model.Undefined()
		switch k {
		case "null":
			v = model.Null()
		case "false":
			v = model.Bool(false)
		case "zero":
			v = model.Number(0)
		case "empty":
			v = model.String("")
		case "unsupported":
			v = model.ObjectValue(model.NewObject())
		}
		rec := record(v).Object()
		rec.Set("licenseText", model.String("not a fallback"))
		rec.Set("noticeFile", model.String("NOTICE"))
		r.Set(k, model.ObjectValue(rec))
	}
	put(t, filepath.Join(root, "source"), []byte("good"))
	r.Set("last", record(model.String("source")))
	if e := w.AsFiles(context.Background(), r, "L"); e != nil {
		t.Fatal(e)
	}
	want := ""
	for _, k := range r.Keys()[:6] {
		want += "no license file found for: " + k + "\n"
	}
	if stderr.String() != want || stdout.Len() != 0 {
		t.Fatal(stderr.String())
	}
	entries, e := os.ReadDir(filepath.Join(root, "L"))
	if e != nil || len(entries) != 1 || entries[0].Name() != "last-LICENSE.txt" {
		t.Fatal(entries, e)
	}
}

func TestRealOverwritePermissionsAndParentConflict(t *testing.T) {
	w, _, _, root := setup(t)
	report := filepath.Join(root, "existing")
	put(t, report, []byte("long stale tail"))
	if e := os.Chmod(report, 0600); e != nil {
		t.Fatal(e)
	}
	if e := w.Deliver(context.Background(), "x", nil, DeliveryOptions{Out: model.String("existing")}); e != nil {
		t.Fatal(e)
	}
	info, e := os.Stat(report)
	if e != nil || info.Mode().Perm() != 0600 || !bytes.Equal(read(t, report), []byte("x")) {
		t.Fatal(info, e)
	}
	put(t, filepath.Join(root, "source"), []byte{0, 255, 13, 10, 65})
	r := model.NewObject()
	r.Set("@scope/a", record(model.String("source")))
	dest := filepath.Join(root, "L/@scope/a-LICENSE.txt")
	put(t, dest, []byte("old trailing content"))
	if e := w.AsFiles(context.Background(), r, "L"); e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(read(t, dest), []byte{0, 255, 13, 10, 65}) {
		t.Fatal("binary overwrite")
	}
	put(t, filepath.Join(root, "block"), []byte("file"))
	if e := w.AsFiles(context.Background(), r, "block/subdir"); e == nil {
		t.Fatal("parent-file conflict accepted")
	}
}

type failingWriter struct {
	b     bytes.Buffer
	cause error
}

func (w *failingWriter) Write(p []byte) (int, error) {
	n, e := w.b.Write(p[:1])
	if e != nil {
		return n, e
	}
	return n, w.cause
}
func TestPartialReportEffectsAndTypedErrors(t *testing.T) {
	cause := errors.New("write failure")
	s := &spyFS{fail: "write:/cwd/out", cause: cause}
	w := New(s, io.Discard, new(sink), "/cwd")
	err := w.Deliver(context.Background(), "report", nil, DeliveryOptions{Out: model.String("out")})
	var f *model.Fault
	if !errors.As(err, &f) || f.Operation != "write" || f.Path != "/cwd/out" || !errors.Is(err, cause) || string(s.stored["/cwd/out"]) != "r" {
		t.Fatal(err, s.stored)
	}
	stream := &failingWriter{cause: cause}
	w = New(new(spyFS), stream, new(sink), "/cwd")
	if e := w.Deliver(context.Background(), "report", nil, DeliveryOptions{}); !errors.Is(e, cause) || stream.b.String() != "r" {
		t.Fatal(e)
	}
	for _, o := range []DeliveryOptions{{Files: model.Bool(true)}, {Out: model.Number(2)}} {
		s = new(spyFS)
		e := New(s, io.Discard, new(sink), "/cwd").Deliver(context.Background(), "x", nil, o)
		if !errors.As(e, &f) || f.Kind != "Type" || len(s.trace) != 0 {
			t.Fatal(e)
		}
	}
	// Null record access is a terminal Type error rather than a missing warning.
	r := model.NewObject()
	r.Set("bad", model.Null())
	e := New(new(spyFS), io.Discard, new(sink), "/cwd").AsFiles(context.Background(), r, "L")
	if !errors.As(e, &f) || f.Kind != "Type" {
		t.Fatal(e)
	}
}

func TestFilesDoesNotInspectInvalidOrUnwritableOut(t *testing.T) {
	for _, out := range []model.Value{model.Bool(true), model.String("blocked/report")} {
		w, stdout, stderr, root := setup(t)
		put(t, filepath.Join(root, "blocked"), []byte("file, not directory"))
		if err := w.Deliver(context.Background(), "ignored", model.NewObject(), DeliveryOptions{Files: model.String("L"), Out: out}); err != nil {
			t.Fatal(err)
		}
		if stdout.Len() != 0 || stderr.Len() != 0 {
			t.Fatal("unexpected streams")
		}
	}
}
