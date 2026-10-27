// Package policy implements the separately timed scan selection stages.
package policy

import (
	"theseus.local/licensechecker/internal/diagnostic"
	"theseus.local/licensechecker/model"
)

// SPDX is the complete shared legacy correction and satisfaction engine.
type SPDX interface {
	Correct(model.Value) (model.Value, error)
	Satisfies(string, string) (bool, error)
}

// Diagnostics emits synchronous fixed diagnostics without exiting the host.
type Diagnostics interface{ Emit(diagnostic.Event) error }

// PreparedPolicies is invocation-owned state prepared before resolution.
type PreparedPolicies struct{ FailOn, OnlyAllow []string }

// PreparedExclude distinguishes disabled exclusion from enabled empty tokens.
// It deliberately contains no SPDX partition; partitioning happens after empty selection.
type PreparedExclude struct {
	Enabled bool
	Tokens  []string
}

// PolicyOptions preserves dynamic option truthiness and receiver types.
type PolicyOptions struct {
	OnlyUnknown, Exclude, Packages, ExcludePackages, ExcludePrivatePackages, FailOn, OnlyAllow model.Value
}

// OptionsFrom projects only the policy options without applying defaults.
func OptionsFrom(o *model.Object) PolicyOptions {
	return PolicyOptions{o.OrdinaryGet("onlyunknown"), o.OrdinaryGet("exclude"), o.OrdinaryGet("packages"), o.OrdinaryGet("excludePackages"), o.OrdinaryGet("excludePrivatePackages"), o.OrdinaryGet("failOn"), o.OrdinaryGet("onlyAllow")}
}

// Selector holds immutable dependencies, never per-scan prepared state.
type Selector struct {
	spdx        SPDX
	diagnostics Diagnostics
}

// New constructs the leaf selector; the scan coordinator owns stage sequencing.
func New(spdx SPDX, diagnostics Diagnostics) *Selector { return &Selector{spdx, diagnostics} }
func typeError(op string) error {
	return &model.Fault{Kind: "Type", Stage: "policy", Operation: op, Message: op + ": incompatible receiver"}
}
