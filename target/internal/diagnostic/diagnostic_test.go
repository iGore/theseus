package diagnostic

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
	"theseus.local/licensechecker/model"
	"time"
)

type failedWriter struct {
	calls int
	short bool
}

func (w *failedWriter) Write(p []byte) (int, error) {
	w.calls++
	if w.short {
		return len(p) - 1, nil
	}
	return 0, io.ErrClosedPipe
}

func TestWriterFailureStops(t *testing.T) {
	for _, short := range []bool{false, true} {
		for _, event := range []Event{{Kind: CommaWarning, Flag: "failOn"}, {Kind: CallbackError, Err: errors.New("detail")}, {Kind: FailOn, Licenses: model.String("MIT")}} {
			w := &failedWriter{short: short}
			l := New(ConfigFrom(model.Environment{Stderr: w}, nil))
			err := l.Emit(event)
			var f *model.Fault
			if !errors.As(err, &f) || f.Kind != "IO" || f.Stage != "diagnostic" || f.Operation != "write" || f.Path != "stderr" || w.calls != 1 {
				t.Fatalf("failure %v, writes %d", err, w.calls)
			}
			want := io.ErrClosedPipe
			if short {
				want = io.ErrShortWrite
			}
			if !errors.Is(err, want) {
				t.Fatal("lost writer cause")
			}
		}
	}
	for _, stream := range []string{"log", "error"} {
		w := &failedWriter{}
		l := New(ConfigFrom(model.Environment{Env: map[string]string{"DEBUG": "*"}, Stdout: w, Stderr: w}, nil))
		var err error
		if stream == "log" {
			err = l.DebugLog("test")
		} else {
			err = l.DebugError(errors.New("test"))
		}
		if !errors.Is(err, io.ErrClosedPipe) || w.calls != 1 {
			t.Fatalf("debug failure: %v", err)
		}
	}
}

func TestSnapshotAndElapsedIsolation(t *testing.T) {
	var a, b bytes.Buffer
	env := map[string]string{"DEBUG": "*", "DEBUG_COLORS": "yes"}
	now := time.Unix(0, 0)
	c := ConfigFrom(model.Environment{Env: env, Stdout: &a, Clock: func() time.Time { return now }}, nil)
	env["DEBUG"] = ""
	l := New(c)
	c.Environment.Env["DEBUG"] = ""
	if err := l.DebugLog("a"); err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Second)
	other := New(ConfigFrom(model.Environment{Env: map[string]string{"DEBUG": "*", "DEBUG_COLORS": "yes"}, Stdout: &b, Clock: func() time.Time { return now }}, nil))
	if err := other.DebugLog("b"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(a.String(), "+0ms") || !strings.Contains(b.String(), "+0ms") {
		t.Fatal("shared elapsed state")
	}
	if err := l.DebugLog("a"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(a.String(), "+1s") {
		t.Fatal("lost instance elapsed")
	}
}

func TestConcurrentLogger(t *testing.T) {
	var b bytes.Buffer
	l := New(ConfigFrom(model.Environment{Env: map[string]string{"DEBUG": "*"}, Stdout: &b}, nil))
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if err := l.DebugLog("test"); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if strings.Count(b.String(), "license-checker:log test\n") != 20 {
		t.Fatal("lost writes")
	}
}
