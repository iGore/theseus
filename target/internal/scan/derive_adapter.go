package scan

import (
	"context"
	"theseus.local/licensechecker/internal/derive"
	"theseus.local/licensechecker/model"
)

// DeriveAdapter bridges the actual F-004 normalized-object producer. It does not
// change field precedence, file reads, mutation or finalization semantics.
type DeriveAdapter struct{ Producer *derive.Deriver }

func (a DeriveAdapter) Derive(ctx context.Context, n *model.Node, o model.DeriveOptions) (*model.Object, error) {
	return a.Producer.DeriveObject(ctx, n.Manifest, derive.Options{CustomFormat: o.CustomFormat, Unknown: o.Unknown, BasePath: o.BasePath, Color: o.Color, OriginalArgs: o.OriginalArgs})
}
func (a DeriveAdapter) NormalizeRecord(r *model.Object, u, c model.Value) error {
	return a.Producer.NormalizeRecord(r, u, c)
}
