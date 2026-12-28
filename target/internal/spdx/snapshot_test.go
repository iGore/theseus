package spdx

import "testing"

func TestVerifySnapshot(t *testing.T) {
	if err := VerifySnapshot(); err != nil {
		t.Fatal(err)
	}
	if err := verifyChecksum([]byte(`["changed"]`), 0xa1012c3c); err == nil {
		t.Fatal("changed checksum accepted")
	}
}
