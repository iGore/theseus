// Package cli composes the callable stages into one invocation lifecycle.
package cli

import (
	"context"
	"errors"
	"io"

	"theseus.local/licensechecker/internal/args"
	"theseus.local/licensechecker/internal/deliver"
	"theseus.local/licensechecker/internal/diagnostic"
	"theseus.local/licensechecker/internal/render"
	"theseus.local/licensechecker/model"
)

type Parser interface {
	Parse([]string) (model.ParseOptions, error)
}
type Scanner interface {
	Scan(context.Context, model.ScanOptions) (model.ScanResult, error)
}
type Preflight interface{ Preflight(*model.Object) error }
type Renderer interface {
	Format(*model.Object, render.RenderOptions) (string, error)
}
type Deliverer interface {
	Deliver(context.Context, string, *model.Object, deliver.DeliveryOptions) error
}
type Logger interface {
	Emit(diagnostic.Event) error
	InspectError(error) error
}

// App holds one invocation's graph. Run never exits the embedding process.
type App struct {
	parser   Parser
	scanner  Scanner
	selector Preflight
	renderer Renderer
	output   Deliverer
	logger   Logger
	env      model.Environment
}

// New installs consumer-owned seams without parsing or performing IO.
func New(p Parser, s Scanner, policy Preflight, r Renderer, d Deliverer, l Logger, env model.Environment) *App {
	return &App{p, s, policy, r, d, l, env.Snapshot()}
}

func (a *App) fatal(err error) int {
	var fault *model.Fault
	if errors.As(err, &fault) && fault.Stage == "diagnostic" && fault.Operation == "write" {
		// The sink already failed. Retrying inspection would write to that
		// same unavailable stream, obscuring the original failure boundary.
		return 1
	}
	var exit *model.PolicyExit
	if !errors.As(err, &exit) || !exit.Emitted {
		// A failed diagnostic write cannot be recovered by recursively logging it.
		_ = a.logger.InspectError(err)
	}
	return 1
}

func (a *App) early(text string, status int) int {
	n, err := io.WriteString(a.env.Stderr, text)
	if err != nil || n != len(text) {
		return 1
	}
	return status
}

// Run parses/defaults once, dispatches early branches, then runs the pipeline.
func (a *App) Run(ctx context.Context) int {
	options, err := a.parser.Parse(nil)
	if err != nil {
		return a.fatal(err)
	}
	in := args.Inputs(options)
	if model.Truthy(in.Help) {
		return a.early(helpText, 0)
	}
	if model.Truthy(in.Version) {
		return a.early("25.0.1\n", 1)
	}
	if err := a.selector.Preflight(options.Values); err != nil {
		return a.fatal(err)
	}
	result, err := a.scanner.Scan(ctx, in.Scan)
	if err != nil {
		return a.fatal(err)
	}
	if result.CallbackErr != nil {
		if err := a.logger.Emit(diagnostic.Event{Kind: diagnostic.CallbackError, Err: result.CallbackErr}); err != nil {
			return 1
		}
	}
	in.Render.CustomFormat = result.CustomFormat
	formatted, err := a.renderer.Format(result.Records, in.Render)
	if err != nil {
		return a.fatal(err)
	}
	if err := a.output.Deliver(ctx, formatted, result.Records, in.Delivery); err != nil {
		return a.fatal(err)
	}
	return 0
}
