// Package args implements the selected static-compat-v1 nopt helper contract.
package args

import (
	"io"
	"theseus.local/licensechecker/model"
)

// Context is explicit; current Argv includes two helper-boundary prefixes.
type Context struct {
	CWD          string
	Argv         []string
	Home         string
	ColorSupport model.Value
	Warnings     io.Writer
}

// Parser owns a snapshot, with no ambient environment/terminal dependency.
type Parser struct{ context Context }

func New(c Context) *Parser {
	if c.Argv != nil {
		c.Argv = append([]string{}, c.Argv...)
	}
	if c.Warnings == nil {
		c.Warnings = io.Discard
	}
	return &Parser{context: c}
}
