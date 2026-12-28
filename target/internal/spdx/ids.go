// Package spdx provides the pinned SPDX identifier datasets.
package spdx

import (
	_ "embed"
	"encoding/json"
	"slices"
)

// spdx-license-ids 3.0.24 data, CC0-1.0.
//
//go:embed ids-active.json
var activeData []byte

//go:embed ids-deprecated.json
var deprecatedData []byte
var activeIDs = decodeIDs(activeData)
var deprecatedIDs = decodeIDs(deprecatedData)

func decodeIDs(data []byte) []string {
	var ids []string
	if err := json.Unmarshal(data, &ids); err != nil {
		panic(err)
	}
	return ids
}
func IsLicenseID(id string) bool {
	return slices.Contains(activeIDs, id) || slices.Contains(deprecatedIDs, id)
}
