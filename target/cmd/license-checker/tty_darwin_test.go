package main

import (
	"os"
	"testing"
)

func TestIsTTYFile(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "file")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if isTTY(f.Fd()) {
		t.Fatal("ordinary file is not a terminal")
	}
}
