package spdx

import (
	"encoding/json"
	"hash/fnv"
	"testing"
)

func TestExceptions(t *testing.T) {
	if !IsException("LLVM-exception") || IsException("Nokia-Qt-exception-1.1") {
		t.Fatal("membership")
	}
	b, _ := json.Marshal(exceptions)
	h := fnv.New32a()
	h.Write(b)
	if len(exceptions) != 66 || h.Sum32() != 0xbbb5b183 {
		t.Fatalf("count %d hash %x", len(exceptions), h.Sum32())
	}
}
