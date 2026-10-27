// Package licensechecker exposes the callable installed-package auditor.
package licensechecker

import (
	"context"
	"theseus.local/licensechecker/internal/args"
	"theseus.local/licensechecker/internal/customformat"
	"theseus.local/licensechecker/internal/deliver"
	"theseus.local/licensechecker/internal/derive"
	"theseus.local/licensechecker/internal/diagnostic"
	"theseus.local/licensechecker/internal/fileio"
	"theseus.local/licensechecker/internal/installed"
	"theseus.local/licensechecker/internal/legacy"
	"theseus.local/licensechecker/internal/npmsemver"
	"theseus.local/licensechecker/internal/policy"
	"theseus.local/licensechecker/internal/render"
	"theseus.local/licensechecker/internal/scan"
	"theseus.local/licensechecker/internal/spdxcompat"
	"theseus.local/licensechecker/internal/style"
	"theseus.local/licensechecker/model"
)

type Environment = model.Environment
type ScanOptions = model.ScanOptions
type ScanResult = model.ScanResult
type ParseOptions = model.ParseOptions
type DeriveOptions = model.DeriveOptions
type Node = model.Node

// Checker holds constructed collaborators, not mutable graph or policy state.
// Concurrent mutation/reuse of the same options bag is unsupported.
type Checker struct {
	env        model.Environment
	parser     *args.Parser
	classifier *derive.Classifier
	deriver    scan.DeriveAdapter
	loader     *customformat.Loader
	renderer   *render.Renderer
	output     *deliver.Writer
	logger     *diagnostic.Logger
	selector   *policy.Selector
	scanner    *scan.Scanner
}

// configReader adapts the synchronous error-as-value configuration contract.
// Scan checks cancellation on both sides of Load; no context is retained.
type configReader struct{ fs fileio.OS }

func (r configReader) ReadFile(p string) ([]byte, error) {
	return r.fs.ReadFile(context.Background(), p)
}

// New snapshots capabilities and constructs concrete components without IO,
// parsing, defaults, scanning, or ambient cwd/environment mutation.
func New(env Environment) *Checker {
	env = env.Snapshot()
	fs := fileio.OS{CWD: env.CWD}
	versions := npmsemver.New()
	spdx := spdxcompat.New(spdxcompat.BaselineData())
	styler := style.New(style.Detect(env))
	logger := diagnostic.New(diagnostic.ConfigFrom(env, styler))
	loader := customformat.New(configReader{fs})
	classifier := derive.NewClassifier(spdx)
	d := scan.DeriveAdapter{Producer: derive.New(fs, classifier, customformat.Projector{}, styler)}
	manifest := installed.NewNormalizer(fs, customformat.DecodeJSON, versions)
	resolver := installed.New(fs, manifest, versions)
	selector := policy.New(spdx, logger)
	return &Checker{
		env: env, parser: args.New(args.Context{CWD: env.CWD, Argv: env.Argv, Home: env.Env["HOME"], ColorSupport: styler.Support(), Warnings: env.Stderr}),
		classifier: classifier, deriver: d, loader: loader, logger: logger, selector: selector,
		scanner:  scan.New(resolver, d, selector, loader, logger),
		renderer: render.New(styler), output: deliver.New(fs, env.Stdout, logger, env.CWD),
	}
}

// Scan does not run CLI defaults or preflight. A terminal error is distinct from
// ScanResult.CallbackErr, which may accompany usable ordered records.
func (c *Checker) Scan(ctx context.Context, options ScanOptions) (ScanResult, error) {
	return c.scanner.Scan(ctx, options)
}

// Stack retains the ancillary indexed aggregator; scans never use it.
type Stack = legacy.Stack

// NewStack constructs a sequential aggregator with sparse indexed results.
func NewStack() *Stack { return legacy.NewStack() }
