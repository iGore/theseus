package model

import (
	"context"
	"errors"
	"fmt"
	"io"
	"testing"
)

func TestFaultChains(t *testing.T) {
	for _, tt := range []struct {
		kind  string
		cause error
	}{{"Cancelled", context.Canceled}, {"IO", io.ErrUnexpectedEOF}} {
		cause := tt.cause
		f := &Fault{Kind: tt.kind, Stage: "delivery", Operation: "read", Path: "/a", Message: "failed", Cause: cause}
		err := fmt.Errorf("outer: %w", fmt.Errorf("inner: %w", f))
		var got *Fault
		if !errors.As(err, &got) || got != f || !errors.Is(err, cause) {
			t.Fatalf("lost fault/cause: %v", err)
		}
		if got.Kind != tt.kind || got.Stage != "delivery" || got.Operation != "read" || got.Path != "/a" {
			t.Fatal("lost failure context")
		}
		var terminal Terminal
		if !errors.As(err, &terminal) {
			t.Fatal("fault is not terminal")
		}
	}
}

func TestPolicyExitChain(t *testing.T) {
	p := &PolicyExit{Code: 1, Emitted: true}
	var got *PolicyExit
	if !errors.As(fmt.Errorf("wrapped: %w", p), &got) || got.Code != 1 || !got.Emitted {
		t.Fatal("lost policy boundary")
	}
}
