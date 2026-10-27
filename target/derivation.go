package licensechecker

import (
	"context"
	"theseus.local/licensechecker/internal/derive"
	"theseus.local/licensechecker/model"
)

// Classify classifies a typed value without normalizing null or Undefined.
func (c *Checker) Classify(v model.Value) (model.Value, error) { return c.classifier.Classify(v) }

// LicenseFiles selects license candidates in source priority order.
func (c *Checker) LicenseFiles(names []string) []string { return derive.LicenseFiles(names) }

// Derive enriches the current normalized node only, without finalization/defaults.
func (c *Checker) Derive(ctx context.Context, n *Node, o DeriveOptions) (*model.Object, error) {
	var view model.PropertyView
	if n != nil {
		view = n.Manifest
	}
	return c.deriver.Producer.DeriveObject(ctx, view, derive.Options{CustomFormat: o.CustomFormat, Unknown: o.Unknown, BasePath: o.BasePath, Color: o.Color, OriginalArgs: o.OriginalArgs})
}

// NormalizeRecord applies the separate private, missing and unknown-star passes.
func (c *Checker) NormalizeRecord(r *model.Object, unknown, color model.Value) error {
	return c.deriver.NormalizeRecord(r, unknown, color)
}
