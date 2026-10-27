package legacy

import (
	"errors"
	"testing"
	"theseus.local/licensechecker/model"
)

func TestDeferredDoneOriginalArgsResultsAndRepeatedCallback(t *testing.T) {
	s := NewStack()
	payload := model.ObjectValue(model.NewObject())
	a := s.Add(func(args []model.Value) (model.Value, error) {
		if len(args) != 3 || !model.StrictEqual(args[2], payload) {
			t.Fatal("original arguments changed")
		}
		return args[1], nil
	})
	b := s.Add(func(args []model.Value) (model.Value, error) { return args[1], nil })
	if e := b(model.Null(), model.String("second")); e != nil {
		t.Fatal(e)
	}
	if e := a(model.Null(), model.String("first"), payload); e != nil {
		t.Fatal(e)
	}
	calls := 0
	s.Done(func(errs model.Value, results *model.Array, data model.Value) {
		calls++
		if errs.Kind() != model.NullKind || !model.StrictEqual(data, payload) || len(results.Elements) != 2 || results.Elements[0].String() != "first" || results.Elements[1].String() != "second" {
			t.Fatal("indexed results/data")
		}
	}, payload)
	if calls != 1 {
		t.Fatal("deferred Done did not test")
	}
	if e := a(model.Null(), model.String("first"), payload); e != nil {
		t.Fatal(e)
	}
	if calls != 2 {
		t.Fatal("repeated completion was guarded")
	}
}

func TestSparseRepeatedAndTerminal(t *testing.T) {
	s := NewStack()
	calls := 0
	var errs model.Value
	s.Done(func(e model.Value, r *model.Array, data model.Value) { calls++; errs = e }, model.String("data"))
	if calls != 1 || errs.Kind() != model.NullKind {
		t.Fatal("zero completion")
	}
	a := s.Add(func(args []model.Value) (model.Value, error) { return args[1], nil })
	b := s.Add(func(args []model.Value) (model.Value, error) { return args[1], nil })
	if e := b(model.String("error"), model.Number(2)); e != nil {
		t.Fatal(e)
	}
	if calls != 1 {
		t.Fatal("early completion")
	}
	if e := a(model.Null(), model.Number(1)); e != nil {
		t.Fatal(e)
	}
	if calls != 2 || len(errs.Array().Elements) != 2 || errs.Array().Elements[0].Kind() != model.UndefinedKind {
		t.Fatal("sparse errors")
	}
	s.Test()
	if calls != 3 {
		t.Fatal("exactly-once guard invented")
	}
	stop := s.Add(func([]model.Value) (model.Value, error) { return model.Value{}, errors.New("thrown") })
	if e := stop(); e == nil || calls != 3 {
		t.Fatal("terminal fn")
	}
}
