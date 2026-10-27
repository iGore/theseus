package deliver

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"theseus.local/licensechecker/internal/diagnostic"
	"theseus.local/licensechecker/internal/fileio"
	"theseus.local/licensechecker/model"
)

func record(path model.Value) model.Value {
	r := model.NewObject()
	r.Set("licenseFile", path)
	return model.ObjectValue(r)
}
func setup(t *testing.T) (*Writer, *bytes.Buffer, *bytes.Buffer, string) {
	t.Helper()
	root := t.TempDir()
	out, errout := new(bytes.Buffer), new(bytes.Buffer)
	logger := diagnostic.New(diagnostic.ConfigFrom(model.Environment{CWD: root, Stdout: out, Stderr: errout}, nil))
	return New(fileio.OS{CWD: root}, out, logger, root), out, errout, root
}
func read(t *testing.T, p string) []byte {
	t.Helper()
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func put(t *testing.T, p string, b []byte) {
	t.Helper()
	if e := os.MkdirAll(filepath.Dir(p), 0777); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(p, b, 0666); e != nil {
		t.Fatal(e)
	}
}
func TestDestinationsAndBytes(t *testing.T) {
	for _, text := range []string{"", "{}\n", "a\r\nb\n", "\"csv\""} {
		for _, files := range []bool{false, true} {
			for _, out := range []bool{false, true} {
				t.Run(text+string(rune('0'+boolint(files)*2+boolint(out))), func(t *testing.T) {
					w, stdout, stderr, root := setup(t)
					o := DeliveryOptions{}
					if files {
						o.Files = model.String("licenses")
					}
					if out {
						o.Out = model.String("nested/report")
					}
					put(t, filepath.Join(root, "nested/report"), []byte("old trailing bytes"))
					if e := w.Deliver(context.Background(), text, model.NewObject(), o); e != nil {
						t.Fatal(e)
					}
					want := ""
					if !files && !out {
						want = text + "\n"
					}
					if stdout.String() != want || stderr.Len() != 0 {
						t.Fatal("streams", stdout.String(), stderr.String())
					}
					got := read(t, filepath.Join(root, "nested/report"))
					if !files && out {
						if string(got) != text {
							t.Fatal("raw bytes", got)
						}
					} else if string(got) != "old trailing bytes" {
						t.Fatal("ignored out overwritten")
					}
				})
			}
		}
	}
	for _, v := range []model.Value{{}, model.Null(), model.Bool(false), model.Number(0), model.Number(math.NaN()), model.String("")} {
		w, out, _, _ := setup(t)
		if e := w.Deliver(context.Background(), "x", nil, DeliveryOptions{Files: v, Out: v}); e != nil || out.String() != "x\n" {
			t.Fatal("falsy", v, e)
		}
	}
}
func boolint(b bool) int {
	if b {
		return 1
	}
	return 0
}
func TestBinaryPathsAndWarnings(t *testing.T) {
	w, out, stderr, root := setup(t)
	binary := []byte{0, 255, 13, 10, 65}
	put(t, filepath.Join(root, "LICENSE"), binary)
	put(t, filepath.Join(root, "project/LICENSE"), []byte("wrong"))
	if e := os.Symlink("LICENSE", filepath.Join(root, "link")); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink("absent", filepath.Join(root, "dangling")); e != nil {
		t.Fatal(e)
	}
	r := model.NewObject()
	r.Set("@scope/pkg@1", record(model.String("link")))
	r.Set("../escape@1", record(model.String("LICENSE")))
	r.Set("missing", record(model.Undefined()))
	r.Set("dangling", record(model.String("dangling")))
	r.Set("text", model.ObjectValue(model.NewObject()))
	if e := w.AsFiles(context.Background(), r, "sandbox/licenses"); e != nil {
		t.Fatal(e)
	}
	for _, p := range []string{"sandbox/licenses/@scope/pkg@1-LICENSE.txt", "sandbox/escape@1-LICENSE.txt"} {
		if !bytes.Equal(read(t, filepath.Join(root, p)), binary) {
			t.Fatal("binary")
		}
	}
	if out.Len() != 0 || stderr.String() != "no license file found for: missing\nno license file found for: dangling\nno license file found for: text\n" {
		t.Fatal("warnings", stderr.String())
	}
	if e := w.AsFiles(context.Background(), nil, "empty"); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(filepath.Join(root, "empty")); e != nil {
		t.Fatal(e)
	}
}

type spyFS struct {
	trace    []string
	fail     string
	cause    error
	stored   map[string][]byte
	cancel   context.CancelFunc
	cancelAt string
}

func (s *spyFS) op(op, p string) error {
	s.trace = append(s.trace, op+":"+p)
	if op+":"+p == s.cancelAt {
		s.cancel()
	}
	if op+":"+p == s.fail {
		return s.cause
	}
	return nil
}
func (s *spyFS) Stat(_ context.Context, p string) (fs.FileInfo, error) { return nil, s.op("stat", p) }
func (s *spyFS) ReadFile(_ context.Context, p string) ([]byte, error) {
	e := s.op("read", p)
	return []byte("bytes"), e
}
func (s *spyFS) MkdirAll(_ context.Context, p string) error { return s.op("mkdir", p) }
func (s *spyFS) WriteFile(_ context.Context, p string, b []byte) error {
	e := s.op("write", p)
	if s.stored == nil {
		s.stored = map[string][]byte{}
	}
	if e != nil {
		b = b[:1]
	}
	s.stored[p] = append([]byte(nil), b...)
	return e
}

type sink struct{ events []diagnostic.Event }

func (s *sink) Emit(e diagnostic.Event) error { s.events = append(s.events, e); return nil }
func three() *model.Object {
	r := model.NewObject()
	for _, k := range []string{"a", "b", "c"} {
		r.Set(k, record(model.String(k)))
	}
	return r
}
func TestPartialFailuresAndOrder(t *testing.T) {
	cause := errors.New("injected")
	for _, fail := range []string{"mkdir:/cwd/L", "read:/cwd/b", "mkdir:/cwd/L", "write:/cwd/L/b-LICENSE.txt"} {
		s := &spyFS{fail: fail, cause: cause}
		events := new(sink)
		w := New(s, io.Discard, events, "/cwd")
		if len(s.trace) != 0 {
			t.Fatal("constructor IO")
		}
		err := w.AsFiles(context.Background(), three(), "L")
		var f *model.Fault
		if !errors.Is(err, cause) || !errors.As(err, &f) || f.Kind != "IO" || f.Stage != "deliver" {
			t.Fatal("fault", err)
		}
		if fail != "mkdir:/cwd/L" {
			if string(s.stored["/cwd/L/a-LICENSE.txt"]) != "bytes" {
				t.Fatal("earlier effect lost")
			}
			for _, op := range s.trace {
				if op == "stat:/cwd/c" {
					t.Fatal("continued")
				}
			}
		}
		if len(events.events) != 0 {
			t.Fatal("read/write converted to missing")
		}
	}
	s := new(spyFS)
	w := New(s, io.Discard, new(sink), "/cwd")
	r := model.NewObject()
	for _, k := range []string{"b", "2", "01", "1", "-0", "4294967295"} {
		r.Set(k, record(model.String(k)))
	}
	r.Delete("b")
	r.Set("b", record(model.String("b")))
	if e := w.AsFiles(context.Background(), r, "L"); e != nil {
		t.Fatal(e)
	}
	var keys []string
	for _, op := range s.trace {
		if len(op) > 5 && op[:5] == "stat:" {
			keys = append(keys, op)
		}
	}
	if !reflect.DeepEqual(keys, []string{"stat:/cwd/1", "stat:/cwd/2", "stat:/cwd/01", "stat:/cwd/-0", "stat:/cwd/4294967295", "stat:/cwd/b"}) {
		t.Fatal(keys)
	}
}

type shortWriter struct{}

func (shortWriter) Write(p []byte) (int, error) { return len(p) - 1, nil }
func TestFailuresCancellationAndStat(t *testing.T) {
	for _, op := range []string{"mkdir:/cwd", "write:/cwd/out"} {
		s := &spyFS{fail: op, cause: fs.ErrPermission}
		w := New(s, io.Discard, new(sink), "/cwd")
		if e := w.Deliver(context.Background(), "hello", nil, DeliveryOptions{Out: model.String("out")}); !errors.Is(e, fs.ErrPermission) {
			t.Fatal(e)
		}
	}
	w := New(new(spyFS), shortWriter{}, new(sink), "/cwd")
	if e := w.Deliver(context.Background(), "x", nil, DeliveryOptions{}); !errors.Is(e, io.ErrShortWrite) {
		t.Fatal(e)
	}
	for _, at := range []string{"before", "mkdir:/cwd/L", "stat:/cwd/a", "read:/cwd/a", "write:/cwd/L/a-LICENSE.txt"} {
		ctx, cancel := context.WithCancel(context.Background())
		s := &spyFS{cancel: cancel, cancelAt: at}
		if at == "before" {
			cancel()
		}
		events := new(sink)
		e := New(s, io.Discard, events, "/cwd").AsFiles(ctx, three(), "L")
		var f *model.Fault
		if !errors.Is(e, context.Canceled) || !errors.As(e, &f) || f.Kind != "Cancelled" || len(events.events) != 0 {
			t.Fatal(at, e)
		}
		cancel()
	}
	s := &spyFS{fail: "stat:/cwd/a", cause: fs.ErrPermission}
	events := new(sink)
	if e := New(s, io.Discard, events, "/cwd").AsFiles(context.Background(), three(), "L"); e != nil || len(events.events) != 1 {
		t.Fatal(e, events.events)
	}
	w, _, stderr, root := setup(t)
	put(t, filepath.Join(root, "good"), []byte("ok"))
	r := model.NewObject()
	r.Set("a", record(model.String("good")))
	r.Set("b", record(model.String(".")))
	r.Set("c", record(model.String("good")))
	if e := w.AsFiles(context.Background(), r, "L"); e == nil || stderr.Len() != 0 {
		t.Fatal("directory read must fail", e)
	}
	if string(read(t, filepath.Join(root, "L/a-LICENSE.txt"))) != "ok" {
		t.Fatal("lost copy")
	}
	if _, e := os.Stat(filepath.Join(root, "L/c-LICENSE.txt")); !errors.Is(e, fs.ErrNotExist) {
		t.Fatal(e)
	}
}
