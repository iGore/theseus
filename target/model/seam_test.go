package model_test

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"

	"theseus.local/licensechecker/internal/customformat"
	"theseus.local/licensechecker/internal/diagnostic"
	"theseus.local/licensechecker/internal/orderedjson"
	"theseus.local/licensechecker/model"
)

func TestLosslessKeyDecodeProjection(t *testing.T) {
	v, err := orderedjson.DecodeJSON([]byte(`{"\ud800":"\udfff","�":"replacement","2":2,"\ud801":1,"\ud800":"\ud800","😀":true}`))
	if err != nil {
		t.Fatal(err)
	}
	high := model.KeyString(model.JSStringFromUnits([]uint16{0xd800}))
	next := model.KeyString(model.JSStringFromUnits([]uint16{0xd801}))
	want := []string{"2", high, "�", next, "😀"}
	if !reflect.DeepEqual(v.Object().Keys(), want) {
		t.Fatalf("keys %q", v.Object().Keys())
	}
	for _, k := range want {
		if got := model.KeyString(model.KeyJSString(k)); got != k {
			t.Fatalf("round trip %q => %q", k, got)
		}
	}
	if model.JSCompare(high, next) >= 0 || model.JSCompare(high, "�") >= 0 {
		t.Fatal("surrogate lexical order lost")
	}
	node, record := model.NewObject(), model.NewObject()
	node.Set(high, model.StringValue(model.JSStringFromUnits([]uint16{0xdfff})))
	if err := (customformat.Projector{}).Project(v, node, record); err != nil {
		t.Fatal(err)
	}
	if got := record.Get(high).JSString().Units(); !reflect.DeepEqual(got, []uint16{0xdfff}) {
		t.Fatalf("projected units %x", got)
	}
	if got := model.KeyJSString(high).Units(); !reflect.DeepEqual(got, []uint16{0xd800}) {
		t.Fatalf("key units %x", got)
	}
	v.Object().Delete(high)
	v.Object().Set(high, model.Null())
	if got := v.Object().Keys(); got[len(got)-1] != high {
		t.Fatal("reinsert did not move slot")
	}
}

type brokenReader struct{ err error }

func (r brokenReader) ReadFile(string) ([]byte, error) { return nil, r.err }

func TestErrorValueFaultInspection(t *testing.T) {
	cause := errors.New("permission denied")
	v := customformat.New(brokenReader{cause}).Load(model.String("/config"))
	if v.Kind() != model.ErrorKind || !model.Truthy(v) {
		t.Fatal("not error-as-value")
	}
	var fault *model.Fault
	if !errors.As(v.Error(), &fault) || fault.Kind != "IO" || fault.Stage != "configuration" || fault.Operation != "readFile" || fault.Path != "/config" || !errors.Is(v.Error(), cause) {
		t.Fatalf("lost structured fault: %#v", v.Error())
	}
	if keys, err := model.OwnKeys(v); err != nil || len(keys) != 0 {
		t.Fatalf("metadata enumerated: %q %v", keys, err)
	}
	if _, ok := any(v.Error()).(model.Terminal); ok {
		t.Fatal("error data marked terminal")
	}
	var output bytes.Buffer
	logger := diagnostic.New(diagnostic.Config{Environment: model.Environment{Stderr: &output}})
	if err := logger.InspectError(v.Error()); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"IO", "configuration", "readFile", "/config", "permission denied"} {
		if !strings.Contains(output.String(), field) {
			t.Fatalf("inspection missing %q: %s", field, output.String())
		}
	}
	v.Error().Properties.Set("message", model.String("own"))
	got, err := model.Property(v, "message")
	if err != nil || got.String() != "own" {
		t.Fatal("own property must shadow hidden message")
	}
	record := model.NewObject()
	if err := (customformat.Projector{}).Project(model.ErrorValueFromFault(fault), model.NewObject(), record); err != nil || len(record.Keys()) != 0 {
		t.Fatal("hidden fault leaked into projection")
	}
}

func TestKeyUnitRoundTrips(t *testing.T) {
	for u := 0; u <= 0xffff; u++ {
		want := []uint16{uint16(u)}
		key := model.KeyString(model.JSStringFromUnits(want))
		if got := model.KeyJSString(key).Units(); !reflect.DeepEqual(got, want) {
			t.Fatalf("unit %x => %x", want, got)
		}
	}
	for _, units := range [][]uint16{{0xd800, 0xdc00}, {0xdbff, 0xdfff}, {0xd800, 'x', 0xdc00}, {0xdfff, 0xd800}, {'a', 0, 0xffff}} {
		if got := model.KeyJSString(model.KeyString(model.JSStringFromUnits(units))).Units(); !reflect.DeepEqual(got, units) {
			t.Fatalf("units %x => %x", units, got)
		}
	}
}

type textReader string

func (r textReader) ReadFile(string) ([]byte, error) { return []byte(r), nil }

func TestErrorValueCategories(t *testing.T) {
	for _, tc := range []struct {
		name            string
		path            model.Value
		kind, operation string
	}{
		{"parse", model.String("/invalid"), "Parse", "JSON.parse"},
		{"path", model.Null(), "Type", "path"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := customformat.New(textReader("{")).Load(tc.path)
			var f *model.Fault
			if !errors.As(v.Error(), &f) || f.Kind != tc.kind || f.Operation != tc.operation {
				t.Fatalf("fault %#v", f)
			}
			if keys, _ := model.OwnKeys(v); len(keys) != 0 {
				t.Fatalf("enumerable metadata %q", keys)
			}
			for _, key := range []string{"kind", "category", "path", "cause", "fault"} {
				got, err := model.Property(v, key)
				if err != nil || got.Kind() != model.UndefinedKind {
					t.Fatalf("metadata property %s leaked", key)
				}
			}
		})
	}
}
