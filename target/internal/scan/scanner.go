package scan

import (
	"context"
	"errors"
	"theseus.local/licensechecker/internal/policy"
	"theseus.local/licensechecker/model"
)

// Scanner binds stage collaborators; all mutable scan state lives in Scan.
type Scanner struct {
	resolver Resolver
	deriver  Deriver
	selector Selector
	loader   ConfigLoader
	logger   Logger
}

// New constructs a coordinator without IO or option defaulting.
func New(r Resolver, d Deriver, s Selector, c ConfigLoader, l Logger) *Scanner {
	return &Scanner{r, d, s, c, l}
}

// Scan preserves recoverable resolver errors with data. Its second return is
// terminal: no completed callback envelope exists on that path.
func (s *Scanner) Scan(ctx context.Context, options model.ScanOptions) (model.ScanResult, error) {
	zero := model.ScanResult{}
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	o := options.Values
	if o == nil {
		o = model.NewObject()
	}
	if err := s.logger.DebugLog("scanning %s", o.OrdinaryGet("start")); err != nil {
		return zero, err
	}
	if p := o.OrdinaryGet("customPath"); model.Truthy(p) {
		o.OrdinarySet("customFormat", s.loader.Load(p))
	}
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	prepared, err := s.selector.PreparePolicies(o)
	if err != nil {
		return zero, err
	}
	// The resolver logger has no error return. Retain its first IO failure
	// and stop before derivation rather than silently losing it.
	var logErr error
	log := func(f string, v ...model.Value) {
		if logErr == nil {
			logErr = s.logger.DebugLog(f, v...)
		}
	}
	root, pending := s.resolver.Resolve(ctx, ResolverOptions(o, log))
	var terminal interface{ Terminal() bool }
	if errors.As(pending, &terminal) && terminal.Terminal() {
		return zero, pending
	}
	if logErr != nil {
		return zero, logErr
	}
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	data, err := Flatten(ctx, root, o, s.deriver)
	if err != nil {
		return zero, err
	}
	exclude, err := s.selector.PrepareExclude(o.OrdinaryGet("exclude"))
	if err != nil {
		return zero, err
	}
	selected := model.NewObject()
	for _, key := range SortedKeys(data) {
		if err := ctx.Err(); err != nil {
			return zero, err
		}
		r := data.Get(key).Object()
		if err := s.deriver.NormalizeRecord(r, o.OrdinaryGet("unknown"), o.OrdinaryGet("color")); err != nil {
			return zero, err
		}
		keep, err := s.selector.KeepUnknown(r, o.OrdinaryGet("onlyunknown"))
		if err != nil {
			return zero, err
		}
		if keep {
			selected.OrdinarySet(key, model.ObjectValue(r))
		}
	}
	if len(selected.Keys()) == 0 {
		pending = errors.New("No packages found in this path..")
	}
	restricted, err := s.selector.ApplyRestrictions(selected, exclude, policy.OptionsFrom(o))
	if err != nil {
		return zero, err
	}
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	if err := s.selector.Enforce(restricted, prepared); err != nil {
		return zero, err
	}
	if pending != nil {
		if err := s.logger.DebugError(pending); err != nil {
			return zero, err
		}
	}
	return model.ScanResult{Records: restricted, CallbackErr: pending, CustomFormat: o.OrdinaryGet("customFormat")}, nil
}
