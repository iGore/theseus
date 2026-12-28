package console

import (
	"fmt"
	"io"
	j "theseus/license-checker/internal/jsvalue"
)

type Console struct{ Stdout, Stderr io.Writer }

func (c *Console) Error(args ...j.Value) { fmt.Fprintln(c.Stderr, Format(args...)) }
