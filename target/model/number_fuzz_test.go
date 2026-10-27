package model

import (
	"math"
	"testing"
)

func FuzzNumberConversion(f *testing.F) {
	for _, n := range []float64{0, math.Copysign(0, -1), 1e-6, 1e21, 1000000000000000128, math.SmallestNonzeroFloat64, math.MaxFloat64, math.Inf(1), math.NaN()} {
		f.Add(math.Float64bits(n))
	}
	f.Fuzz(func(t *testing.T, bits uint64) {
		n := math.Float64frombits(bits)
		s, err := ToJSString(Number(n))
		if err != nil {
			t.Fatal(err)
		}
		got, err := ToNumber(StringValue(s))
		if err != nil || !(math.IsNaN(n) && math.IsNaN(got) || got == n) {
			t.Fatalf("roundtrip %x -> %q -> %v (%v)", bits, s.String(), got, err)
		}
	})
}
