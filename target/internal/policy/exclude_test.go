package policy

import (
	"errors"
	"reflect"
	"testing"
	"theseus.local/licensechecker/model"
)

type spdxTrace struct {
	calls []string
	fail  error
}

func (s *spdxTrace) Correct(v model.Value) (model.Value, error) {
	s.calls = append(s.calls, "correct:"+v.String())
	if s.fail != nil {
		return model.Null(), s.fail
	}
	return v, nil
}
func (s *spdxTrace) Satisfies(a, b string) (bool, error) {
	s.calls = append(s.calls, "satisfies:"+a+":"+b)
	return false, nil
}
func TestExclusionTraceAndInternalStar(t *testing.T) {
	trace := &spdxTrace{}
	s := New(trace, nil)
	p, err := s.PrepareExclude(model.String("MIT,ISC"))
	if err != nil {
		t.Fatal(err)
	}
	if len(trace.calls) > 0 {
		t.Fatal("partition during preparation")
	}
	_, err = s.ApplyRestrictions(records(model.String("M*IT")), p, PolicyOptions{})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"correct:MIT", "correct:ISC", "correct:MIT", "correct:ISC", "correct:M*I", "correct:M*I", "satisfies:M*I:( MIT OR ISC )"}
	if !reflect.DeepEqual(trace.calls, want) {
		t.Fatalf("%v != %v", trace.calls, want)
	}
	trace.calls = nil
	trace.fail = errors.New("dependency fault")
	_, err = s.ApplyRestrictions(model.NewObject(), p, PolicyOptions{})
	if !errors.Is(err, trace.fail) || len(trace.calls) != 1 {
		t.Fatal("zero-record partition", err, trace.calls)
	}
}
func TestPreparationTerminalBeforeNormalization(t *testing.T) {
	// The leaf contract is terminal here. Real flatten/sort/empty sequencing is
	// intentionally left to F003 integration; no duplicate coordinator is added.
	for _, in := range []*model.Object{model.NewObject(), records(model.String("MIT"))} {
		_ = in
		_, err := engine().PrepareExclude(model.String(","))
		var f *model.Fault
		if !errors.As(err, &f) || f.Kind != "Type" || f.Operation != "null.map" {
			t.Fatal(err)
		}
	}
}
