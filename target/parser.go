package licensechecker

import (
	"theseus.local/licensechecker/internal/args"
	"theseus.local/licensechecker/model"
)

// RawResult retains raw options and original, cooked and remaining arguments.
type RawResult = model.RawResult

// Option describes a single ordered command-line schema entry.
type Option = args.Option

// OptionType identifies the source parser's option validation category.
type OptionType = args.OptionType

// Raw parses supplied argv, or the construction-time argv snapshot when nil.
func (c *Checker) Raw(argv []string) (RawResult, error) { return c.parser.Raw(argv) }

// Parse parses argv and applies CLI defaults once.
func (c *Checker) Parse(argv []string) (ParseOptions, error) { return c.parser.Parse(argv) }

// Defaults mutates the supplied bag, or parses the captured argv when nil.
func (c *Checker) Defaults(o *model.Object) (ParseOptions, error) { return c.parser.Defaults(o) }

// Has reparses captured argv, independently of earlier explicitly supplied argv.
func (c *Checker) Has(name string) (bool, error) { return c.parser.Has(name) }

// Known returns a fresh copy of the ordered option schema.
func (c *Checker) Known() []Option { return c.parser.Known() }

// Shorts returns fresh alias slices for h and v.
func (c *Checker) Shorts() map[string][]string { return c.parser.Shorts() }
