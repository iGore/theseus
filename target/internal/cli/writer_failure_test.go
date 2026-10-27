package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"testing"
	"theseus.local/licensechecker/internal/diagnostic"
	"theseus.local/licensechecker/internal/policy"
	"theseus.local/licensechecker/internal/spdxcompat"
	"theseus.local/licensechecker/model"
)

type brokenDiagnosticWriter struct{ calls int }

func (w *brokenDiagnosticWriter) Write([]byte) (int, error) {
	w.calls++
	return 0, errors.New("sink unavailable")
}

func TestDiagnosticWriterFailureStopsWithoutReinspection(t *testing.T) {
	for _, flag := range []string{"failOn", "onlyAllow"} {
		t.Run(flag, func(t *testing.T) {
			w := &brokenDiagnosticWriter{}
			var out bytes.Buffer
			env := model.Environment{Stdout: &out, Stderr: w}
			logger := diagnostic.New(diagnostic.ConfigFrom(env, nil))
			s := &lifecycle{t: t, options: model.NewObject()}
			s.options.Set(flag, model.String("MIT,ISC"))
			selector := policy.New(spdxcompat.New(spdxcompat.BaselineData()), logger)
			a := New(s, s, selector, s, s, logger, env)
			if status := a.Run(context.Background()); status != 1 || w.calls != 1 || len(s.calls) != 1 || out.Len() != 0 {
				t.Fatalf("status %d writes %d stages %v", status, w.calls, s.calls)
			}
		})
	}
	// errors.As must also suppress inspection of a wrapped emitted policy exit.
	s := &lifecycle{t: t, options: model.NewObject(), scanErr: fmt.Errorf("wrapped: %w", &model.PolicyExit{Code: 1, Emitted: true})}
	a := New(s, s, s, s, s, s, model.Environment{})
	if a.Run(context.Background()) != 1 || s.calls[len(s.calls)-1] != "scan" {
		t.Fatal(s.calls)
	}
}
