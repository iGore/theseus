package spdx

type Engine struct{ tables Tables }

func New(t Tables) *Engine { return &Engine{tables: t} }
func (e *Engine) IsLicenseID(id string) bool {
	for _, group := range [][]string{e.tables.Current, e.tables.Deprecated} {
		for _, s := range group {
			if s == id {
				return true
			}
		}
	}
	return false
}
func (e *Engine) IsException(id string) bool {
	for _, s := range e.tables.Exceptions {
		if s == id {
			return true
		}
	}
	return false
}
func (e *Engine) LicenseIDs() []string { return append([]string(nil), e.tables.Current...) }
