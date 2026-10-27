package model

import (
	"bytes"
	"testing"
	"time"
)

func TestEnvironmentSnapshot(t *testing.T) {
	var out bytes.Buffer
	now := func() time.Time { return time.Unix(3, 0) }
	e := Environment{CWD: "/work", Argv: []string{"node", "tool", "--json"}, Env: map[string]string{"HOME": "/u"}, Stdout: &out, Clock: now}
	s := e.Snapshot()
	e.Argv[2] = "bad"
	e.Env["HOME"] = "bad"
	if s.Argv[2] != "--json" || s.Env["HOME"] != "/u" || s.Stdout != &out || s.Clock().Unix() != 3 {
		t.Fatal(s)
	}
	empty := (Environment{Argv: []string{}}).Snapshot()
	if empty.Argv == nil {
		t.Fatal("empty collapsed into nil")
	}
}
