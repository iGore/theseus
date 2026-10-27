// Package legacy retains the standalone indexed Stack helper, not scan state.
package legacy

import "theseus.local/licensechecker/model"

type Stack struct {
	errors, results *model.Array
	finished, total int
	callback        func(model.Value, *model.Array, model.Value)
	data            model.Value
}

func NewStack() *Stack { return &Stack{errors: model.NewArray(), results: model.NewArray()} }

// Add returns a completion which passes all original arguments to fn.
func (s *Stack) Add(fn func([]model.Value) (model.Value, error)) func(...model.Value) error {
	i := s.total
	s.total++
	return func(args ...model.Value) error {
		if len(args) > 0 && model.Truthy(args[0]) {
			if err := s.errors.SetIndex(i, args[0]); err != nil {
				return err
			}
		}
		s.finished++
		v, e := fn(args)
		if e != nil {
			return e
		}
		if err := s.results.SetIndex(i, v); err != nil {
			return err
		}
		s.Test()
		return nil
	}
}
func (s *Stack) Test() {
	if s.finished >= s.total && s.callback != nil {
		e := model.Null()
		if len(s.errors.Elements) > 0 {
			e = model.ArrayValue(s.errors)
		}
		s.callback(e, s.results, s.data)
	}
}
func (s *Stack) Done(cb func(model.Value, *model.Array, model.Value), data model.Value) {
	s.callback = cb
	s.data = data
	s.Test()
}
