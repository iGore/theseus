package spdx

import (
	_ "embed"
	"encoding/json"
)

//go:embed data/current.json
var currentData []byte

//go:embed data/deprecated.json
var deprecatedData []byte

//go:embed data/exceptions.json
var exceptionsData []byte

type Tables struct{ Current, Deprecated, Exceptions []string }

func PinnedTables() Tables {
	var t Tables
	if json.Unmarshal(currentData, &t.Current) != nil || json.Unmarshal(deprecatedData, &t.Deprecated) != nil || json.Unmarshal(exceptionsData, &t.Exceptions) != nil {
		panic("invalid embedded SPDX data")
	}
	return t
}
