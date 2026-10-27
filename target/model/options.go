package model

// ParseOptions holds the complete mutable parsed bag without a lossy schema.
type ParseOptions struct{ Values *Object }

// ScanOptions is a distinct non-defaulting wrapper over the caller's bag.
type ScanOptions struct{ Values *Object }

// RawResult retains the full bag (including argv) and independent token copies.
type RawResult struct {
	Values                   *Object
	Original, Cooked, Remain []string
}
