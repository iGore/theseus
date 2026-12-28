package records

import "theseus/license-checker/internal/jsvalue"

type Set struct{ entries *jsvalue.Object }

func NewSet() *Set                               { return &Set{entries: jsvalue.NewObject()} }
func (s *Set) Set(key string, v *jsvalue.Object) { s.entries.Set(key, jsvalue.ObjectValue(v)) }
func (s *Set) Get(key string) (*jsvalue.Object, bool) {
	v, ok := s.entries.Get(key)
	if !ok || v.Kind != jsvalue.ObjectKind {
		return nil, false
	}
	return v.Object, true
}
func (s *Set) Keys() []string    { return s.entries.Keys() }
func (s *Set) Delete(key string) { s.entries.Delete(key) }
