package policy

import "theseus/license-checker/internal/diag"

type Policy struct{ console *diag.Console }

func New(console *diag.Console) *Policy { return &Policy{console: console} }
