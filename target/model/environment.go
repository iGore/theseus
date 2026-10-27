package model

import (
	"io"
	"time"
)

// Environment is an explicitly supplied invocation snapshot, not ambient state.
type Environment struct {
	CWD                  string
	Argv                 []string
	Env                  map[string]string
	Stdout, Stderr       io.Writer
	StdoutTTY, StderrTTY bool
	Clock                func() time.Time
}

// Snapshot copies mutable external token and environment inputs, retaining IO
// and clock capabilities. It never changes cwd or applies parser defaults.
func (e Environment) Snapshot() Environment {
	if e.Argv != nil {
		e.Argv = append([]string{}, e.Argv...)
	}
	if e.Env != nil {
		m := make(map[string]string, len(e.Env))
		for k, v := range e.Env {
			m[k] = v
		}
		e.Env = m
	}
	return e
}
