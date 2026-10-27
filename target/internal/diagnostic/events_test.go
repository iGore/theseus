package diagnostic

import (
	"bytes"
	"errors"
	"testing"
	"theseus.local/licensechecker/model"
)

func TestFixedEvents(t *testing.T) {
	for _, tt := range []struct {
		event Event
		want  string
	}{
		{Event{Kind: PolicyConflict}, "--failOn and --onlyAllow can not be used at the same time. Choose one or the other.\n"},
		{Event{Kind: CommaWarning, Flag: "failOn"}, "Warning: As of v17 the --failOn argument takes semicolons as delimeters instead of commas (some license names can contain commas)\n"},
		{Event{Kind: CommaWarning, Flag: "onlyAllow"}, "Warning: As of v17 the --onlyAllow argument takes semicolons as delimeters instead of commas (some license names can contain commas)\n"},
		{Event{Kind: FailOn, Licenses: model.String("MIT")}, "Found license defined by the --failOn flag: \"MIT\". Exiting.\n"},
		{Event{Kind: OnlyAllow, Package: model.String("p@1"), Licenses: model.ArrayValue(model.NewArray(model.String("ISC"), model.String("BSD")))}, "Package \"p@1\" is licensed under \"ISC,BSD\" which is not permitted by the --onlyAllow flag. Exiting.\n"},
		{Event{Kind: MissingExport, Package: model.String("p@1")}, "no license file found for: p@1\n"},
	} {
		var out, errout bytes.Buffer
		l := New(ConfigFrom(model.Environment{Stdout: &out, Stderr: &errout}, nil))
		if err := l.Emit(tt.event); err != nil {
			t.Fatal(err)
		}
		if errout.String() != tt.want || out.Len() != 0 {
			t.Fatalf("got %q / %q; want %q", out.String(), errout.String(), tt.want)
		}
	}
}

func TestCallbackPrefix(t *testing.T) {
	var b bytes.Buffer
	l := New(ConfigFrom(model.Environment{Stderr: &b}, nil))
	if err := l.Emit(Event{Kind: CallbackError, Err: errors.New("line one\nline two")}); err != nil {
		t.Fatal(err)
	}
	if b.String() != "Found error\nError: line one\nline two\n" {
		t.Fatalf("got %q", b.String())
	}
}
