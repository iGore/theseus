package spdxcompat

import (
	"crypto/sha256"
	"fmt"
	"testing"
)

func TestPinnedAssetBytes(t *testing.T) {
	// Independently retrieved unpkg assets and package-directory SRI metadata.
	for name, want := range map[string]string{"licenses": "48cefea0687aa6142877b567dd1ba2d93b51ad4614a54f7551de1a7aafd3300c", "deprecated": "cd564167570f54997be571c2452392424f9d909754e9b7054e80041723e888c7", "exceptions": "32201c006949b5c1f5e61304ba16f9be0f6a57e8dd8eac2930e5cb89183291bd"} {
		b, err := assets.ReadFile("data/" + name + ".json")
		if err != nil {
			t.Fatal(err)
		}
		if got := fmt.Sprintf("%x", sha256.Sum256(b)); got != want {
			t.Errorf("%s hash %s != %s", name, got, want)
		}
	}
	d := BaselineData()
	e := New(d)
	d.Licenses[0] = "bad"
	if _, err := e.Parse("0BSD"); err != nil {
		t.Fatal("mutable engine")
	}
	if BaselineData().Licenses[0] != "0BSD" {
		t.Fatal("mutable baseline")
	}
}
