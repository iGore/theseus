package cli

import (
	"context"
	"theseus.local/licensechecker/internal/args"
	"theseus.local/licensechecker/internal/customformat"
	"theseus.local/licensechecker/internal/deliver"
	"theseus.local/licensechecker/internal/derive"
	"theseus.local/licensechecker/internal/diagnostic"
	"theseus.local/licensechecker/internal/fileio"
	"theseus.local/licensechecker/internal/installed"
	"theseus.local/licensechecker/internal/npmsemver"
	"theseus.local/licensechecker/internal/policy"
	"theseus.local/licensechecker/internal/render"
	"theseus.local/licensechecker/internal/scan"
	"theseus.local/licensechecker/internal/spdxcompat"
	"theseus.local/licensechecker/internal/style"
	"theseus.local/licensechecker/model"
)

type configReader struct{ fs fileio.OS }

func (r configReader) ReadFile(path string) ([]byte, error) {
	return r.fs.ReadFile(context.Background(), path)
}

// NewProduction constructs exactly one graph, matching the root callable recipe
// without importing it or applying CLI defaults to callable scans.
func NewProduction(env model.Environment) *App {
	env = env.Snapshot()
	fs := fileio.OS{CWD: env.CWD}
	versions := npmsemver.New()
	spdx := spdxcompat.New(spdxcompat.BaselineData())
	styler := style.New(style.Detect(env))
	logger := diagnostic.New(diagnostic.ConfigFrom(env, styler))
	loader := customformat.New(configReader{fs})
	projector := customformat.Projector{}
	classifier := derive.NewClassifier(spdx)
	deriver := scan.DeriveAdapter{Producer: derive.New(fs, classifier, projector, styler)}
	manifest := installed.NewNormalizer(fs, customformat.DecodeJSON, versions)
	resolver := installed.New(fs, manifest, versions)
	selector := policy.New(spdx, logger)
	scanner := scan.New(resolver, deriver, selector, loader, logger)
	parser := args.New(args.Context{CWD: env.CWD, Argv: env.Argv, Home: env.Env["HOME"], ColorSupport: styler.Support(), Warnings: env.Stderr})
	renderer := render.New(styler)
	output := deliver.New(fs, env.Stdout, logger, env.CWD)
	return New(parser, scanner, selector, renderer, output, logger, env)
}
