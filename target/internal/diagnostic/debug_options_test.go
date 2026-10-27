package diagnostic

import (
	"math"
	"testing"
	"theseus.local/licensechecker/model"
)

func TestOptionConversion(t *testing.T) {
	o := parseOptions(map[string]string{"debug_SHOW_HIDDEN": "enabled", "DEBUG_COLORS": "off", "DEBUG_DEPTH": "null", "DEBUG_MAX_ARRAY_LENGTH": "0x10", "DEBUG_BREAK_LENGTH": "80", "DEBUG_UNKNOWN": "nonsense", "DEBUG_EMPTY": ""})
	if !model.Truthy(o["showHidden"]) || model.Truthy(o["colors"]) || o["depth"].Kind() != model.NullKind || o["maxArrayLength"].Number() != 16 || o["breakLength"].Number() != 80 || !math.IsNaN(o["unknown"].Number()) || o["empty"].Number() != 0 {
		t.Fatalf("bad conversion: %#v", o)
	}
	l := New(ConfigFrom(model.Environment{Env: map[string]string{"DEBUG_DEPTH": "7"}}, nil))
	copy := l.InspectionOptions()
	copy["depth"] = model.Number(0)
	if l.InspectionOptions()["depth"].Number() != 7 {
		t.Fatal("mutable options escaped")
	}
}

func TestNumericFormatting(t *testing.T) {
	for _, tt := range []struct {
		c    byte
		v    model.Value
		want float64
	}{{'d', model.Bool(true), 1}, {'d', model.Null(), 0}, {'i', model.String("12px"), 12}, {'i', model.String("-0x10 trailing"), -16}, {'f', model.String("1.5px"), 1.5}} {
		got, err := numericFormat(tt.c, tt.v)
		if err != nil || got != tt.want {
			t.Fatalf("%c: %v %v", tt.c, got, err)
		}
	}
}
