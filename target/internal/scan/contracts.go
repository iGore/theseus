// Package scan owns traversal and the scan-stage consumer contracts.
package scan

import (
	"context"
	"theseus.local/licensechecker/internal/policy"
	"theseus.local/licensechecker/model"
)

type Resolver interface {
	Resolve(context.Context, model.ResolveOptions) (*model.Node, error)
}
type Deriver interface {
	Derive(context.Context, *model.Node, model.DeriveOptions) (*model.Object, error)
	NormalizeRecord(*model.Object, model.Value, model.Value) error
}
type ConfigLoader interface{ Load(model.Value) model.Value }

// Selector keeps preparation, per-record selection and terminal policy distinct.
type Selector interface {
	PreparePolicies(*model.Object) (policy.PreparedPolicies, error)
	PrepareExclude(model.Value) (policy.PreparedExclude, error)
	KeepUnknown(*model.Object, model.Value) (bool, error)
	ApplyRestrictions(*model.Object, policy.PreparedExclude, policy.PolicyOptions) (*model.Object, error)
	Enforce(*model.Object, policy.PreparedPolicies) error
}

type Logger interface {
	DebugLog(string, ...model.Value) error
	DebugError(error) error
}
