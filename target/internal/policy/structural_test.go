package policy

import (
	"bytes"
	"errors"
	"reflect"
	"testing"
	"theseus.local/licensechecker/internal/diagnostic"
	"theseus.local/licensechecker/internal/spdxcompat"
	"theseus.local/licensechecker/model"
)

type brokenSink struct{ err error }

func (s brokenSink) Emit(diagnostic.Event) error { return s.err }
func TestPolicyFailureAndLiteralColor(t *testing.T) {
	var b bytes.Buffer
	s := New(spdxcompat.New(spdxcompat.BaselineData()), diagnostic.New(diagnostic.Config{Environment: model.Environment{Stderr: &b}}))
	// Literal ANSI is neither stripped for strict failOn nor substring onlyAllow.
	in := records(model.String("\x1b[31mMIT\x1b[39m"), model.String("ISC"))
	if err := s.Enforce(in, PreparedPolicies{FailOn: []string{"MIT"}}); err != nil {
		t.Fatal(err)
	}
	if err := s.Enforce(in, PreparedPolicies{OnlyAllow: []string{"MIT", "ISC"}}); err != nil {
		t.Fatal(err)
	}
	if err := s.Enforce(in, PreparedPolicies{OnlyAllow: []string{"MIT"}}); err == nil {
		t.Fatal("second violation lost")
	}
	if b.String() != "Package \"b@1\" is licensed under \"ISC\" which is not permitted by the --onlyAllow flag. Exiting.\n" {
		t.Fatal(b.String())
	}
	// Private removal happens before enforcement, never an extra empty error.
	b.Reset()
	in = records(model.String("UNLICENSED"))
	in.Get("a@1").Object().Set("private", model.ArrayValue(model.NewArray()))
	restricted, err := s.ApplyRestrictions(in, PreparedExclude{}, PolicyOptions{ExcludePrivatePackages: model.Bool(true)})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Enforce(restricted, PreparedPolicies{OnlyAllow: []string{"MIT"}}); err != nil || b.Len() != 0 {
		t.Fatal(err, b.String())
	}
	for _, v := range []model.Value{model.Bool(true), model.ArrayValue(model.NewArray(model.String("MIT")))} {
		o := model.NewObject()
		o.Set("failOn", v)
		if _, err := s.PreparePolicies(o); err == nil {
			t.Fatal("bad split receiver")
		}
	}
	if err := s.Enforce(records(model.Number(1)), PreparedPolicies{OnlyAllow: []string{"MIT"}}); err == nil {
		t.Fatal("bad indexOf receiver")
	}
	sentinel := errors.New("write failed")
	s = New(nil, brokenSink{sentinel})
	if err := s.Enforce(records(model.String("MIT")), PreparedPolicies{FailOn: []string{"MIT"}}); !errors.Is(err, sentinel) {
		t.Fatal("emission error replaced", err)
	}
}
func TestRestrictionOrderAndState(t *testing.T) {
	s := engine()
	in := model.NewObject()
	for _, k := range []string{"11", "2", "z@1", "a@1"} {
		in.Set(k, model.ObjectValue(record(model.String("MIT"))))
	}
	got, err := s.ApplyRestrictions(in, PreparedExclude{}, PolicyOptions{ExcludePackages: model.String("z@1")})
	if err != nil || !reflect.DeepEqual(got.Keys(), []string{"2", "11", "a@1"}) {
		t.Fatal(got, err)
	}
	// Public prepared slices belong to each invocation, not the shared selector.
	o := model.NewObject()
	o.Set("failOn", model.String("MIT"))
	a, err := s.PreparePolicies(o)
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.PreparePolicies(model.NewObject())
	if err != nil || len(b.FailOn) != 0 {
		t.Fatal(b, err)
	}
	a.FailOn[0] = "ISC"
	c, err := s.PreparePolicies(o)
	if err != nil || c.FailOn[0] != "MIT" {
		t.Fatal(c, err)
	}
	for _, opt := range []PolicyOptions{{Packages: model.Bool(true)}, {ExcludePackages: model.Bool(true)}} {
		if _, err := s.ApplyRestrictions(in, PreparedExclude{}, opt); err == nil {
			t.Fatal("split error missing")
		}
	}
}
func TestConcurrentIndependentPreparedState(t *testing.T) {
	s := engine()
	for i := 0; i < 20; i++ {
		t.Run("scan", func(t *testing.T) {
			t.Parallel()
			p, err := s.PrepareExclude(model.String("MIT"))
			if err != nil {
				t.Fatal(err)
			}
			got, err := s.ApplyRestrictions(records(model.String("MIT"), model.String("ISC")), p, PolicyOptions{})
			if err != nil || !reflect.DeepEqual(got.Keys(), []string{"b@1"}) {
				t.Fatal(got, err)
			}
		})
	}
}
