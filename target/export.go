package licensechecker

import (
	"context"
	"theseus.local/licensechecker/model"
)

// AsFiles exports raw license bytes without scanning, rendering or defaults.
func (c *Checker) AsFiles(ctx context.Context, records *model.Object, outDir string) error {
	return c.output.AsFiles(ctx, records, outDir)
}
