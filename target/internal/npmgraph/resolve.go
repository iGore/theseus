package npmgraph

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"theseus/license-checker/internal/jsvalue"
)

type GraphFS interface {
	ResolveGraph(context.Context, string) (*Node, error)
}

// GraphCompletionFS separates callback errors from fatal completion failures.
type GraphCompletionFS interface {
	GraphFS
	ResolveGraphCompletion(context.Context, string) (Result, error)
}
type Scheduler interface{ Schedule(func()) }
type Logger interface{ Log(...string) }

type Resolver struct {
	fs        GraphFS
	scheduler Scheduler
	engine    SPDX
	debug     Logger
}

func NewResolver(fs GraphFS, scheduler Scheduler, engine SPDX, debug Logger) *Resolver {
	return &Resolver{fs: fs, scheduler: scheduler, engine: engine, debug: debug}
}

type ResolveOptions struct {
	Start       string
	Depth       any
	Dev         bool
	Production  bool
	Development bool
}

func normalizeResolveOptions(opts ResolveOptions) ResolveOptions {
	depth := math.Inf(1)
	switch v := opts.Depth.(type) {
	case float64:
		depth = v
	case int:
		depth = float64(v)
	case jsvalue.Value:
		if v.Kind == jsvalue.Number {
			depth = v.Data.(float64)
		}
	}
	if depth < 0 {
		depth = 0
	}
	opts.Depth = depth
	if opts.Production || opts.Development {
		opts.Dev = false
	}
	return opts
}

func validateStart(start jsvalue.Value) error {
	if start.Kind == jsvalue.String {
		return nil
	}
	kind := "object"
	switch start.Kind {
	case jsvalue.Number:
		kind = "number"
	case jsvalue.Boolean:
		kind = "boolean"
	case jsvalue.UndefinedKind:
		kind = "undefined"
	}
	return fmt.Errorf(`TypeError [ERR_INVALID_ARG_TYPE]: The "paths[0]" argument must be of type string. Received type %s (%s)`, kind, jsvalue.ToString(start))
}

func ValidateStart(start jsvalue.Value) error { return validateStart(start) }

type Result struct {
	Root        *Node
	CallbackErr error
}

func (r *Resolver) Resolve(ctx context.Context, opts ResolveOptions) (Result, error) {
	opts = normalizeResolveOptions(opts)
	var root *Node
	var err error
	if fs, ok := r.fs.(GraphCompletionFS); ok {
		result, fatal := fs.ResolveGraphCompletion(ctx, opts.Start)
		if fatal != nil {
			return Result{}, fatal
		}
		return result, nil
	} else if r.fs != nil {
		root, err = r.fs.ResolveGraph(ctx, opts.Start)
	} else {
		if err = ctx.Err(); err != nil {
			return Result{}, err
		}
		if _, e := os.Lstat(opts.Start); os.IsNotExist(e) {
			return Result{Root: NewArrayRoot()}, nil
		}
		manifest, e := readManifest(opts.Start)
		if e == nil && manifest.Kind == jsvalue.Null {
			return Result{}, fmt.Errorf("TypeError: Cannot read properties of null (reading 'bundledDependencies')")
		}
		root, err = readTree(ctx, opts.Start, treeOptions{depth: opts.Depth.(float64), dev: opts.Dev, engine: r.engine, scheduler: r.scheduler, debug: r.debug})
	}
	if err != nil {
		return Result{}, err
	}
	return Result{Root: root}, nil
}

func ResolveInstalled(start, name string) (string, bool) {
	dir := filepath.Clean(start)
	for {
		if filepath.Base(dir) != "node_modules" {
			candidate := filepath.Join(dir, "node_modules", name)
			if info, err := os.Stat(candidate); err == nil && info.IsDir() {
				return candidate, true
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", false
}
