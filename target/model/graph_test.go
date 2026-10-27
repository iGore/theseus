package model

import (
	"errors"
	"testing"
)

func TestLogicalViewIdentity(t *testing.T) {
	a := NewNode(NewObject())
	b := NewNode(NewObject())
	a.Root = true
	a.Path = "/a"
	a.Declarations = NewObject()
	a.SetEdge(Edge{Name: "b", Node: b})
	b.SetEdge(Edge{Name: "a", Node: a})
	a.Sync()
	b.Sync()
	if a.Manifest.Get("dependencies").Object().Get("b").Object() != b.Manifest || b.Manifest.Get("dependencies").Object().Get("a").Object() != a.Manifest {
		t.Fatal("reference copied")
	}
	b.Manifest.Set("readme", String("later"))
	if a.Manifest.Get("dependencies").Object().Get("b").Object().Get("readme").String() != "later" {
		t.Fatal("stale view")
	}
	var o DeriveOptions
	if o.OriginalArgs != nil {
		t.Fatal("nil args")
	}
	err := errors.New("recoverable")
	r := ScanResult{Records: NewObject(), CallbackErr: err, CustomFormat: Null()}
	if r.Records == nil || !errors.Is(r.CallbackErr, err) || r.CustomFormat.Kind() != NullKind {
		t.Fatal("callback/result carrier")
	}
}
