package spdx

import (
	_ "embed"
	"slices"
)

// spdx-exceptions 2.5.0 active data, CC-BY-3.0.
//
//go:embed exceptions.json
var exceptionData []byte
var exceptions = decodeIDs(exceptionData)

func IsException(id string) bool { return slices.Contains(exceptions, id) }
