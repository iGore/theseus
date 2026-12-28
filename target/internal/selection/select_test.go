package selection

import (
	"errors"
	"reflect"
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func TestPendingAtBoundary(t *testing.T) {
	prior := errors.New("resolver")
	empty := records.NewSet()
	if got := pendingAtBoundary(empty, prior); got == nil || got.Error() != "Error: No packages found in this path.." {
		t.Fatal(got)
	}
	empty.Set("a", jsvalue.NewObject())
	if got := pendingAtBoundary(empty, prior); got != prior {
		t.Fatal(got)
	}
	if got := pendingAtBoundary(empty, nil); got != nil {
		t.Fatal(got)
	}
}

func TestResultPairIdentity(t *testing.T) {
	set := records.NewSet()
	err := errors.New("pending")
	r := Result{Records: set, Pending: err}
	if r.Records != set || r.Pending != err {
		t.Fatal("result does not preserve pair identity")
	}
	var zero Result
	if zero.Records != nil || zero.Pending != nil {
		t.Fatal("result zero value is not nil")
	}
}
func TestSelect(t *testing.T) {
	keysOrError := func(r Result, err error) ([]string, error) {
		if err != nil {
			return nil, err
		}
		if r.Records == nil {
			return nil, errors.New("selection returned nil records")
		}
		return r.Records.Keys(), nil
	}
	if _, err := keysOrError(Result{}, errors.New("boom")); err == nil || err.Error() != "boom" {
		t.Fatalf("simulated failure: %v", err)
	}
	s := records.NewSet()
	for _, tc := range []struct{ k, l string }{{"i@1.0.0", "UNKNOWN"}, {"g@1.0.0", "MIT*"}, {"e@1.0.0", "GPL-2.0*"}, {"d@1.0.0", "Apache*"}, {"b@1.0.0", "BSD-3-Clause"}, {"extra@1.0.0", "BSD-2-Clause"}, {"a@1.0.0", "ISC"}} {
		o := jsvalue.NewObject()
		o.Set("licenses", jsvalue.String(tc.l))
		s.Set(tc.k, o)
	}
	for _, tc := range []struct {
		opts Options
		want []string
	}{{Options{OnlyUnknown: true}, []string{"d@1.0.0", "e@1.0.0", "g@1.0.0", "i@1.0.0"}}, {Options{Exclude: "BSD"}, []string{"a@1.0.0", "d@1.0.0", "e@1.0.0", "g@1.0.0", "i@1.0.0"}}, {Options{Packages: "not-installed@1.0.0"}, nil}} {
		r, e := (Selector{}).Select(s, nil, tc.opts)
		keys, err := keysOrError(r, e)
		if err != nil {
			t.Fatalf("%+v: %v", tc, err)
		}
		if len(keys) != len(tc.want) || (len(tc.want) > 0 && !reflect.DeepEqual(keys, tc.want)) {
			t.Fatalf("%+v: %v", tc, keys)
		}
	}
	r, e := (Selector{}).Select(s, nil, Options{Exclude: ","})
	if e == nil || e.Error() != "TypeError: Cannot read properties of null (reading 'map')" || r.Records != nil {
		t.Fatalf("%+v %v", r, e)
	}
}
func TestEmptyAndFatalSelection(t *testing.T) {
	s := realisticFixture(t)
	for _, k := range []string{"d@1.0.0", "e@1.0.0", "g@1.0.0", "i@1.0.0"} {
		r, _ := s.Get(k)
		r.Set("licenses", jsvalue.String("MIT"))
	}
	r, e := (Selector{}).Select(s, nil, Options{OnlyUnknown: true})
	if e != nil || r.Pending == nil || r.Pending.Error() != "Error: No packages found in this path.." || len(r.Records.Keys()) != 0 {
		t.Fatalf("%+v %v", r, e)
	}
	r, e = (Selector{}).Select(s, nil, Options{Packages: "not-installed@1.0.0"})
	if e != nil || r.Pending != nil || len(r.Records.Keys()) != 0 {
		t.Fatalf("%+v %v", r, e)
	}
	s = realisticFixture(t)
	b, _ := s.Get("b@1.0.0")
	b.Set("licenses", jsvalue.Array([]jsvalue.Value{jsvalue.String("UNKNOWN"), jsvalue.Number(7)}))
	for _, tc := range []struct {
		s             *records.Set
		exclude, want string
	}{{s, "BSD", "TypeError: license.indexOf is not a function"}, {realisticFixture(t), "Public Domain", "TypeError: Cannot read properties of null (reading 'type')"}} {
		calls := 0
		r, e = (Selector{}).Select(tc.s, nil, Options{Exclude: tc.exclude})
		if e == nil || e.Error() != tc.want || r.Records != nil {
			t.Fatalf("%+v %v", r, e)
		}
		if e == nil {
			Deliver(r, func(error) { calls++ }, func(error, *records.Set) { calls++ })
		}
		if calls != 0 {
			t.Fatal(calls)
		}
	}
}
