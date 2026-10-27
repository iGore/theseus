package licensechecker_test

import (
	"bytes"
	"testing"
	checker "theseus.local/licensechecker"
	"theseus.local/licensechecker/model"
)

func TestPublicParserFacade(t *testing.T) {
	var out, stderr bytes.Buffer
	argv := []string{"node", "tool", "--json"}
	env := checker.Environment{CWD: t.TempDir(), Argv: argv, Stdout: &out, Stderr: &stderr}
	c := checker.New(env)
	argv[2] = "--csv" // constructor snapshot, not ambient argv
	var raw checker.RawResult
	var err error
	if raw, err = c.Raw(nil); err != nil || !model.Truthy(raw.Values.Get("json")) {
		t.Fatal(raw, err)
	}
	if raw, err = c.Raw([]string{}); err != nil || raw.Values.Get("json").Kind() != model.UndefinedKind {
		t.Fatal(raw, err)
	}
	if yes, err := c.Has("json"); err != nil || !yes {
		t.Fatal(yes, err)
	}
	if yes, err := c.Has("csv"); err != nil || yes {
		t.Fatal(yes, err)
	}
	p, err := c.Parse([]string{"node", "tool", "--direct"})
	if err != nil || p.Values.Get("direct").Number() != 0 {
		t.Fatal(p, err)
	}
	q, err := c.Defaults(p.Values)
	if err != nil || q.Values != p.Values || q.Values.Get("direct").Number() == 0 {
		t.Fatal(q, err)
	}
	if q, err = c.Defaults(nil); err != nil || !model.Truthy(q.Values.Get("json")) {
		t.Fatal(q, err)
	}
	known := c.Known()
	if len(known) != 25 {
		t.Fatal(known)
	}
	known[0].Name = "bad"
	shorts := c.Shorts()
	shorts["h"][0] = "bad"
	if c.Known()[0].Name != "production" || c.Shorts()["h"][0] != "--help" {
		t.Fatal("schema alias")
	}
	if out.Len() != 0 || stderr.Len() != 0 {
		t.Fatal("helper output", out.String(), stderr.String())
	}
}
