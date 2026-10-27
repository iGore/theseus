package scan

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"theseus.local/licensechecker/internal/policy"
	"theseus.local/licensechecker/model"
)

// stages records observable boundaries, including failures before callback.
type stages struct {
	events            []string
	root              *model.Node
	bag               *model.Object
	pending, terminal error
	fail              string
	keep, remove      bool
	format            model.Value
}

func (s *stages) event(e string) error {
	s.events = append(s.events, e)
	if s.fail == e {
		return s.terminal
	}
	return nil
}
func (s *stages) DebugLog(string, ...model.Value) error { return s.event("debug") }
func (s *stages) DebugError(error) error                { return s.event("error") }
func (s *stages) Load(model.Value) model.Value          { s.event("load"); return s.format }
func (s *stages) PreparePolicies(o *model.Object) (policy.PreparedPolicies, error) {
	s.bag = o
	return policy.PreparedPolicies{}, s.event("policies")
}
func (s *stages) Resolve(_ context.Context, o model.ResolveOptions) (*model.Node, error) {
	s.event("resolve")
	if o.Start.String() != "./unchanged" || o.Depth.Kind() != model.BoolKind || !o.Dev || o.Log == nil {
		panic("forwarding/defaults regression")
	}
	return s.root, s.pending
}
func (s *stages) Derive(_ context.Context, n *model.Node, o model.DeriveOptions) (*model.Object, error) {
	if o.OriginalArgs != s.bag || !model.StrictEqual(o.CustomFormat, s.bag.Get("customFormat")) {
		panic("bag copied")
	}
	r := model.NewObject()
	r.Set("licenses", n.Manifest.Get("name"))
	return r, s.event("derive:" + n.Manifest.Get("name").String())
}
func (s *stages) NormalizeRecord(r *model.Object, _, _ model.Value) error {
	return s.event("normalize:" + r.Get("licenses").String())
}
func (s *stages) PrepareExclude(model.Value) (policy.PreparedExclude, error) {
	return policy.PreparedExclude{}, s.event("exclude")
}
func (s *stages) KeepUnknown(r *model.Object, _ model.Value) (bool, error) {
	return s.keep, s.event("keep:" + r.Get("licenses").String())
}
func (s *stages) ApplyRestrictions(r *model.Object, _ policy.PreparedExclude, _ policy.PolicyOptions) (*model.Object, error) {
	err := s.event("restrictions")
	if s.remove {
		r = model.NewObject()
	}
	return r, err
}
func (s *stages) Enforce(*model.Object, policy.PreparedPolicies) error { return s.event("enforce") }
func scanBag() *model.Object {
	o := model.NewObject()
	o.Set("start", model.String("./unchanged"))
	o.Set("direct", model.Bool(true))
	return o
}
func runStages(s *stages, o *model.Object) (model.ScanResult, error) {
	return New(s, s, s, s, s).Scan(context.Background(), model.ScanOptions{Values: o})
}

func TestCoordinatorExactOrderAndUTF16(t *testing.T) {
	r := node("z", "1", true, false)
	r.SetEdge(model.Edge{Name: "bmp", Node: node("\ue000", "1", false, false)})
	r.SetEdge(model.Edge{Name: "astral", Node: node("😀", "1", false, false)})
	s := &stages{root: r, keep: true, format: model.Null(), pending: errors.New("recoverable")}
	o := scanBag()
	o.Set("customPath", model.String("format"))
	o.Set("customFormat", model.Bool(true))
	got, err := runStages(s, o)
	if err != nil || got.CallbackErr != s.pending || got.CustomFormat.Kind() != model.NullKind || o.Get("customFormat").Kind() != model.NullKind {
		t.Fatal(got, err)
	}
	want := []string{"debug", "load", "policies", "resolve", "derive:z", "derive:\ue000", "derive:😀", "exclude", "normalize:z", "keep:z", "normalize:😀", "keep:😀", "normalize:\ue000", "keep:\ue000", "restrictions", "enforce", "error"}
	if !reflect.DeepEqual(s.events, want) {
		t.Fatalf("%q", s.events)
	}
	if !reflect.DeepEqual(got.Records.Keys(), []string{"z@1", "😀@1", "\ue000@1"}) {
		t.Fatal(got.Records.Keys())
	}
}

func TestCoordinatorErrorAndEmptyChannels(t *testing.T) {
	for _, x := range []struct {
		keep, remove bool
		emptyErr     bool
	}{{true, false, false}, {false, false, true}, {true, true, false}} {
		s := &stages{root: node("x", "1", true, false), keep: x.keep, remove: x.remove, pending: errors.New("input")}
		got, err := runStages(s, scanBag())
		if err != nil {
			t.Fatal(err)
		}
		if x.emptyErr {
			if got.CallbackErr.Error() != "No packages found in this path.." {
				t.Fatal(got.CallbackErr)
			}
		} else if got.CallbackErr != s.pending {
			t.Fatal("resolver error lost")
		}
	}
	for _, stage := range []string{"debug", "policies", "derive:x", "exclude", "normalize:x", "keep:x", "restrictions", "enforce", "error"} {
		t.Run(stage, func(t *testing.T) {
			s := &stages{root: node("x", "1", true, false), keep: true, pending: errors.New("input"), terminal: errors.New(stage), fail: stage}
			got, err := runStages(s, scanBag())
			if err != s.terminal || got.Records != nil || got.CallbackErr != nil || s.events[len(s.events)-1] != stage {
				t.Fatal(got, err, s.events)
			}
		})
	}
}

func TestCoordinatorExcludeBeforeEmptyEvenFalsy(t *testing.T) {
	for _, empty := range []bool{false, true} {
		r := node("x", "1", true, false)
		if empty {
			r.Manifest.Set("version", model.Undefined())
		}
		s := &stages{root: r, keep: true, terminal: errors.New("tokenizer"), fail: "exclude"}
		got, err := runStages(s, scanBag())
		if err != s.terminal || got.CallbackErr != nil || got.Records != nil || s.events[len(s.events)-1] != "exclude" {
			t.Fatal(got, err, s.events)
		}
	}
}
