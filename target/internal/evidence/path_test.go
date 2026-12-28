package evidence

import "testing"

func TestEvidencePath(t *testing.T) {
	p := "/audit/desk/node_modules/d/LICENSE"
	if got := EvidencePath("/audit/desk", p, true); got != "node_modules/d/LICENSE" {
		t.Fatal(got)
	}
	if got := EvidencePath("/audit/desk", p, false); got != p {
		t.Fatal(got)
	}
}
