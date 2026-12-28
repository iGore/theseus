package spdx

import (
	"bytes"
	"encoding/json"
	"fmt"
	"hash/fnv"
)

func verifyChecksum(data []byte, want uint32) error {
	var compact bytes.Buffer
	if err := json.Compact(&compact, data); err != nil {
		return err
	}
	h := fnv.New32a()
	_, _ = h.Write(compact.Bytes())
	if h.Sum32() != want {
		return fmt.Errorf("snapshot checksum mismatch")
	}
	return nil
}

// VerifySnapshot checks the pinned datasets and their cross-relations.
func VerifySnapshot() error {
	for _, x := range []struct {
		data     []byte
		checksum uint32
	}{{activeData, 0xa1012c3c}, {deprecatedData, 0x86c8945a}, {exceptionData, 0xbbb5b183}, {[]byte(`["Nokia-Qt-exception-1.1"]`), 0x9452600e}, {rangeData, 0xa64106b1}} {
		if err := verifyChecksum(x.data, x.checksum); err != nil {
			return err
		}
	}
	if len(activeIDs) != 708 || len(deprecatedIDs) != 26 || len(exceptions) != 66 || len(Ranges()) != 36 || len(CorrectionTables().Generated) != 93 {
		return fmt.Errorf("snapshot count mismatch")
	}
	seen := map[string]bool{}
	for _, id := range append(append([]string{}, activeIDs...), deprecatedIDs...) {
		if seen[id] {
			return fmt.Errorf("duplicate license")
		}
		seen[id] = true
	}
	for _, id := range exceptions {
		if seen[id] {
			return fmt.Errorf("overlapping exception")
		}
		seen[id] = true
	}
	for _, f := range Ranges() {
		for _, entry := range f {
			var s string
			if json.Unmarshal(entry, &s) == nil {
				if !IsLicenseID(s) {
					return fmt.Errorf("unknown range identifier")
				}
				continue
			}
			var ids []string
			if err := json.Unmarshal(entry, &ids); err != nil {
				return err
			}
			for _, id := range ids {
				if !IsLicenseID(id) {
					return fmt.Errorf("unknown range identifier")
				}
			}
		}
	}
	return nil
}
