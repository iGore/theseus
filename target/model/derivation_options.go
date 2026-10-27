package model

// DeriveOptions forwards the original bag; nil OriginalArgs is meaningful.
type DeriveOptions struct {
	CustomFormat, Unknown, BasePath, Color Value
	OriginalArgs                           *Object
}
