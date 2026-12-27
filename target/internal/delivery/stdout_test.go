package delivery

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

type failedWriter struct{}

func (failedWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestDeliverRoot(t *testing.T) {
	var b bytes.Buffer
	err := DeliverRoot(&b, "└─ foo\n   └─ licenses: MIT\n")
	if err != nil || b.String() != "└─ foo\n   └─ licenses: MIT\n\n" {
		t.Fatalf("%q %v", b.String(), err)
	}
	if err := DeliverRoot(failedWriter{}, "x"); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
}

func TestDeliverRootReportForms(t *testing.T) {
	for _, report := range []string{"{}\n", "\"module name\",\"license\",\"repository\"", ""} {
		var b bytes.Buffer
		if err := DeliverRoot(&b, report); err != nil || b.String() != report+"\n" {
			t.Fatalf("%q %v", b.String(), err)
		}
	}
	if err := DeliverRoot(failedWriter{}, "{}\n"); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
}

func TestPresentCallbackError(t *testing.T) {
	var b bytes.Buffer
	PresentCallbackError(&b, errors.New("No packages found in this path.."))
	if b.String() != "Found error\nError: No packages found in this path..\n" {
		t.Fatal(b.String())
	}
}

func TestCallbackErrorCases(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want string
	}{
		{nil, ""},
		{errors.New("broken"), "Found error\nError: broken\n"},
		{errors.New("No packages found in this path.."), "Found error\nError: No packages found in this path..\n"},
	} {
		var b bytes.Buffer
		PresentCallbackError(&b, tc.err)
		if b.String() != tc.want {
			t.Fatalf("got %q want %q", b.String(), tc.want)
		}
	}
}
