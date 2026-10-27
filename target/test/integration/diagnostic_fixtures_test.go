package integration

import (
	"bytes"
	"testing"
	"theseus.local/licensechecker/internal/diagnostic"
	"theseus.local/licensechecker/model"
)

// These exercise only the fixed emission seam, not policy/export decision or
// process status. Owning-stage and CLI status acceptance remains outstanding.
func TestDiagnosticFixedFixtureBytes(t *testing.T) {
	for _, tt := range []struct {
		id    string
		event diagnostic.Event
	}{
		{"D-conflict", diagnostic.Event{Kind: diagnostic.PolicyConflict}},
		{"D-failOn", diagnostic.Event{Kind: diagnostic.FailOn, Licenses: model.String("MIT")}},
		{"D-onlyAllow", diagnostic.Event{Kind: diagnostic.OnlyAllow, Package: model.String("alpha@1.0.0"), Licenses: model.String("MIT")}},
		{"D-missing-export", diagnostic.Event{Kind: diagnostic.MissingExport, Package: model.String("alpha@1.0.0")}},
	} {
		t.Run(tt.id, func(t *testing.T) {
			root := fixtureRoot(t)
			base := "diagnostics/" + tt.id + "/"
			var m struct {
				Stdout, Stderr string
				ExpectedStatus int `json:"expectedStatus"`
			}
			readFixtureJSON(t, root, base+"manifest.json", &m)
			var out, errout bytes.Buffer
			l := diagnostic.New(diagnostic.ConfigFrom(model.Environment{Stdout: &out, Stderr: &errout}, nil))
			if err := l.Emit(tt.event); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(out.Bytes(), readFixture(t, root, base+m.Stdout)) || !bytes.Equal(errout.Bytes(), readFixture(t, root, base+m.Stderr)) {
				t.Fatalf("fixture mismatch stdout=%q stderr=%q", out.Bytes(), errout.Bytes())
			}
		})
	}
}
