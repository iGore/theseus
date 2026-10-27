package derive

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"theseus.local/licensechecker/internal/customformat"
	"theseus.local/licensechecker/model"
)

// orderedFS changes only listings/failures, never current working directory.
type orderedFS struct {
	testFS
	names            []string
	calls            []string
	failOp, failPath string
	cause            error
	readCount        int
	onRead           func()
}

func (f *orderedFS) fail(op, p string) error {
	f.calls = append(f.calls, op+":"+filepath.Base(p))
	if f.failOp == op && (f.failPath == "" || filepath.Base(p) == f.failPath) {
		return f.cause
	}
	return nil
}
func (f *orderedFS) Stat(ctx context.Context, p string) (fs.FileInfo, error) {
	if e := f.fail("stat", p); e != nil {
		return nil, e
	}
	return f.testFS.Stat(ctx, p)
}
func (f *orderedFS) Lstat(ctx context.Context, p string) (fs.FileInfo, error) {
	if e := f.fail("lstat", p); e != nil {
		return nil, e
	}
	return f.testFS.Lstat(ctx, p)
}
func (f *orderedFS) ReadFile(ctx context.Context, p string) ([]byte, error) {
	f.readCount++
	if e := f.fail("read", p); e != nil {
		return nil, e
	}
	b, e := f.testFS.ReadFile(ctx, p)
	if f.onRead != nil {
		f.onRead()
	}
	return b, e
}
func (f *orderedFS) ReadDirNames(ctx context.Context, p string) ([]string, error) {
	if e := f.fail("list", p); e != nil {
		return nil, e
	}
	if f.names != nil {
		return append([]string(nil), f.names...), nil
	}
	return f.testFS.ReadDirNames(ctx, p)
}
func write(t *testing.T, root, p, s string) {
	t.Helper()
	if e := os.WriteFile(filepath.Join(root, p), []byte(s), 0644); e != nil {
		t.Fatal(e)
	}
}

func TestFileFallbackAllGuardsAndFirstIndex(t *testing.T) {
	root := t.TempDir()
	write(t, root, "LICENSE", "no known text")
	write(t, root, "LICENCE", "The ISC License")
	write(t, root, "NOTICE", "n")
	write(t, root, "NOTICE.txt", "n")
	for _, tt := range []struct {
		license string
		want    model.Value
	}{
		{`"MIT"`, model.String("MIT")}, {`"nonsense"`, model.String("ISC*")},
		{`"http://example.com"`, model.String("ISC*")},
		{`["UNKNOWN","MIT"]`, model.String("ISC*")},
		{`["UNKNOWN-extra","MIT"]`, model.ArrayValue(model.NewArray(model.String("UNKNOWN-extra"), model.String("MIT")))},
		{`["Custom:","MIT"]`, model.String("ISC*")},
		{`["Custom: URL","MIT"]`, model.ArrayValue(model.NewArray(model.String("Custom: URL"), model.String("MIT")))},
	} {
		t.Run(tt.license, func(t *testing.T) {
			f := &orderedFS{names: []string{"LICENCE", "LICENSE", "NOTICE.txt", "NOTICE"}}
			n := object(t, `{"readme":"already here","license":`+tt.license+`}`)
			n.Set("path", model.String(root))
			d := New(f, classifier(), customformat.Projector{}, plainStyle{})
			r, e := d.DeriveObject(context.Background(), n, Options{})
			if e != nil {
				t.Fatal(e)
			}
			assertValue(t, r.Get("licenses"), tt.want)
			assertValue(t, r.Get("licenseFile"), model.String(filepath.Join(root, "LICENSE")))
			assertValue(t, r.Get("noticeFile"), model.String(filepath.Join(root, "NOTICE")))
		})
	}
	for _, typ := range []string{"directory", "symlink"} {
		t.Run(typ, func(t *testing.T) {
			r2 := t.TempDir()
			write(t, r2, "LICENCE", "The ISC License")
			if typ == "directory" {
				if e := os.Mkdir(filepath.Join(r2, "LICENSE"), 0755); e != nil {
					t.Fatal(e)
				}
			} else {
				if e := os.Symlink("LICENCE", filepath.Join(r2, "LICENSE")); e != nil {
					t.Fatal(e)
				}
			}
			n := object(t, `{"license":[],"readme":"skip"}`)
			n.Set("path", model.String(r2))
			d := New(&orderedFS{names: []string{"LICENSE", "LICENCE"}}, classifier(), customformat.Projector{}, plainStyle{})
			r, e := d.DeriveObject(context.Background(), n, Options{CustomFormat: model.ObjectValue(model.NewObject())})
			if e != nil {
				t.Fatal(e)
			}
			assertValue(t, r.Get("licenses"), model.String("ISC*"))
			for _, k := range []string{"licenseFile", "licenseText", "copyright"} {
				if _, ok := r.Lookup(k); ok {
					t.Fatal("promoted later candidate", k)
				}
			}
		})
	}
}

func TestFileGatesReadsAndRetainedProjection(t *testing.T) {
	root := t.TempDir()
	write(t, root, "LICENSE", "no copyright")
	write(t, root, "NOTICE", "n")
	f := &orderedFS{names: []string{"LICENSE", "NOTICE"}}
	n := object(t, `{"license":"MIT","readme":"skip"}`)
	n.Set("path", model.String(root))
	d := New(f, classifier(), customformat.Projector{}, plainStyle{})
	r, e := d.DeriveObject(context.Background(), n, Options{CustomFormat: model.ObjectValue(object(t, `{"licenseFile":false,"licenseText":false,"copyright":"keep","noticeFile":false}`))})
	if e != nil {
		t.Fatal(e)
	}
	if f.readCount != 1 {
		t.Fatal("expected copyright read only", f.calls)
	}
	assertValue(t, r.Get("copyright"), model.String("keep"))
	if _, ok := r.Lookup("licenseFile"); ok {
		t.Fatal("ignored licenseFile gate")
	}
	if _, ok := r.Lookup("licenseText"); ok {
		t.Fatal("ignored licenseText gate")
	}
	assertValue(t, r.Get("noticeFile"), model.String(filepath.Join(root, "NOTICE")))
	f.readCount = 0
	if _, e = d.DeriveObject(context.Background(), n, Options{CustomFormat: model.ObjectValue(model.NewObject())}); e != nil {
		t.Fatal(e)
	}
	if f.readCount != 2 {
		t.Fatal("text and copyright are independent reads", f.calls)
	}
}

func TestFaultTimingAndREADMEPartialMutation(t *testing.T) {
	root := t.TempDir()
	write(t, root, "README.md", "The ISC License")
	write(t, root, "LICENSE", "MIT")
	cause := errors.New("injected IO failure")
	for _, tt := range []struct{ op, path, wantOp string }{{"read", "README.md", "readFile"}, {"list", "", "readdir"}, {"lstat", "LICENSE", "lstat"}, {"read", "LICENSE", "readFile"}} {
		t.Run(tt.op+tt.path, func(t *testing.T) {
			f := &orderedFS{names: []string{"LICENSE", "README.md"}, failOp: tt.op, failPath: tt.path, cause: cause}
			d := New(f, classifier(), customformat.Projector{}, plainStyle{})
			n := model.NewObject()
			n.Set("path", model.String(root))
			n.Set("license", model.String("http://example.com"))
			_, e := d.DeriveObject(context.Background(), n, Options{})
			var fault *model.Fault
			if !errors.Is(e, cause) || !errors.As(e, &fault) || fault.Kind != "IO" || fault.Stage != "derive" || fault.Operation != tt.wantOp {
				t.Fatalf("fault: %#v %v", fault, e)
			}
			if tt.path != "README.md" {
				assertValue(t, n.Get("readme"), model.String("The ISC License"))
			}
			last := f.calls[len(f.calls)-1]
			if last != tt.op+":"+func() string {
				if tt.path != "" {
					return tt.path
				}
				return filepath.Base(root)
			}() {
				t.Fatal("work continued", f.calls)
			}
		})
	}
	// existsSync suppresses stat failures, but cancellation must remain terminal.
	f := &orderedFS{failOp: "stat", cause: cause}
	n := model.NewObject()
	n.Set("path", model.String(root))
	d := New(f, classifier(), customformat.Projector{}, plainStyle{})
	if _, e := d.DeriveObject(context.Background(), n, Options{}); e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	f = &orderedFS{names: []string{"LICENSE"}, onRead: cancel}
	d = New(f, classifier(), customformat.Projector{}, plainStyle{})
	n = model.NewObject()
	n.Set("path", model.String(root))
	_, e := d.DeriveObject(ctx, n, Options{})
	var fault *model.Fault
	if !errors.As(e, &fault) || fault.Kind != "Cancelled" {
		t.Fatal(e)
	}
	assertValue(t, n.Get("readme"), model.String("The ISC License"))
	if !reflect.DeepEqual(f.calls, []string{"stat:README.md", "read:README.md"}) {
		t.Fatal("cancellation timing", f.calls)
	}
}

func TestUTF8AndUTF16Boundary(t *testing.T) {
	for _, tt := range []struct {
		b []byte
		s string
	}{{[]byte{0xe2, 0x82}, "�"}, {[]byte{0xed, 0xa0, 0x80}, "���"}, {[]byte{0xc0, 0xaf}, "��"}, {[]byte{0xf0, 0x9f, 0x92}, "�"}, {[]byte{0xe2, 0x82, 'a'}, "�a"}} {
		if s := decodeUTF8(tt.b); s != tt.s {
			t.Errorf("%x -> %q", tt.b, s)
		}
	}
	v, ok := Copyright("©opyright A")
	if !ok || v.String() != "©opyright A" {
		t.Fatal(v, ok)
	}
	if len(LicenseFiles([]string{"LICENSE-ß"})) != 1 {
		t.Fatal("full uppercase")
	}
	// Lone surrogate survives repository mutation and custom projection unchanged.
	n := model.NewObject()
	repo := model.NewObject()
	u := append(model.NewJSString("git://github.com/").Units(), 0xd800)
	u = append(u, model.NewJSString(".git").Units()...)
	repo.Set("url", model.StringValue(model.JSStringFromUnits(u)))
	n.Set("repository", model.ObjectValue(repo))
	n.Set("readme", model.String("skip"))
	n.Set("license", model.String("MIT"))
	key := model.KeyString(model.JSStringFromUnits([]uint16{0xd801}))
	n.Set(key, model.StringValue(model.JSStringFromUnits([]uint16{0xd802})))
	format := model.NewObject()
	format.Set(key, model.String("default"))
	d := New(testFS{}, classifier(), customformat.Projector{}, plainStyle{})
	r, e := d.DeriveObject(context.Background(), n, Options{CustomFormat: model.ObjectValue(format)})
	if e != nil {
		t.Fatal(e)
	}
	want := append(model.NewJSString("https://github.com/").Units(), 0xd800)
	assertValue(t, r.Get("repository"), model.StringValue(model.JSStringFromUnits(want)))
	assertValue(t, r.Get(key), n.Get(key))
}

func TestInvalidUTF8FileAndNoticeTypes(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "LICENSE"), []byte{'A', 0xe2, 0x82, '\n', 0xed, 0xa0, 0x80}, 0644); err != nil {
		t.Fatal(err)
	}
	write(t, root, "NOTICE", "regular")
	if err := os.Mkdir(filepath.Join(root, "NOTICE.txt"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("NOTICE", filepath.Join(root, "NOTICE.md")); err != nil {
		t.Fatal(err)
	}
	n := object(t, `{"license":"MIT","readme":"present"}`)
	n.Set("path", model.String(root))
	d := New(&orderedFS{names: []string{"LICENSE", "NOTICE", "NOTICE.md", "NOTICE.txt"}}, classifier(), customformat.Projector{}, plainStyle{})
	r, err := d.DeriveObject(context.Background(), n, Options{CustomFormat: model.ObjectValue(model.NewObject()), OriginalArgs: model.NewObject()})
	if err != nil {
		t.Fatal(err)
	}
	assertValue(t, r.Get("licenseText"), model.String("A�\n���"))
	assertValue(t, r.Get("noticeFile"), model.String(filepath.Join(root, "NOTICE")))
	v, err := filePath(model.String("/p"), "/p/LICENSE")
	if err != nil {
		t.Fatal(err)
	}
	assertValue(t, v, model.String("LICENSE"))
	v, err = filePath(model.String("/p"), "/p")
	if err != nil {
		t.Fatal(err)
	}
	assertValue(t, v, model.String(""))
}
