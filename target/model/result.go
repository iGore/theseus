package model

// ScanResult denotes callback completion, distinct from a terminal return error.
type ScanResult struct {
	Records      *Object
	CallbackErr  error
	CustomFormat Value
}
