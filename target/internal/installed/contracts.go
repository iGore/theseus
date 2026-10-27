// Package installed reconstructs installed logical dependency graphs offline.
package installed

import (
	"context"
	"io/fs"
	"theseus.local/licensechecker/model"
)

// FS is the resolver/normalizer's native filesystem boundary.
type FS interface {
	ReadFile(context.Context, string) ([]byte, error)
	Stat(context.Context, string) (fs.FileInfo, error)
	Lstat(context.Context, string) (fs.FileInfo, error)
	ReadDirNames(context.Context, string) ([]string, error)
	Realpath(context.Context, string) (string, error)
}

// Versions isolates npm-loose grammar from graph policy.
type Versions interface {
	Clean(string) string
	ValidRange(string) bool
	Satisfies(string, string) bool
}

// ManifestReader returns a normalized mutable ordered descriptor.
type ManifestReader interface {
	Read(context.Context, string) (model.Value, error)
}

// Decoder is supplied by the sole F-009 ordered JSON implementation.
type Decoder func([]byte) (model.Value, error)
