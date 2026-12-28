package selection

import (
	"bytes"
	"errors"
	"reflect"
	"testing"
	"theseus/license-checker/internal/diag"
	"theseus/license-checker/internal/records"
)

func TestDeliver(t *testing.T) {
	e := errors.New("Error: No packages found in this path..")
	s := records.NewSet()
	for _, pending := range []error{e, nil} {
		var calls []string
		Deliver(Result{Records: s, Pending: pending}, func(got error) {
			if got != pending {
				t.Fatal(got)
			}
			calls = append(calls, "log")
		}, func(got error, r *records.Set) {
			if got != pending || r != s {
				t.Fatal("identity")
			}
			calls = append(calls, "callback")
		})
		want := []string{"callback"}
		if pending != nil {
			want = []string{"log", "callback"}
		}
		if !reflect.DeepEqual(calls, want) {
			t.Fatal(calls)
		}
	}
	for _, tc := range []struct{ debug, want string }{{"license-checker:error", "license-checker:error Error: No packages found in this path..\n"}, {"", ""}} {
		var b bytes.Buffer
		l := diag.NewLoggers(diag.Config{Env: map[string]string{"DEBUG": tc.debug, "DEBUG_HIDE_DATE": "1", "DEBUG_COLORS": "no"}, Stderr: &b})
		Deliver(Result{Records: s, Pending: e}, l.Error, func(error, *records.Set) {})
		if b.String() != tc.want {
			t.Fatalf("%q", b.String())
		}
	}
}
