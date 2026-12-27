package jsvalue

import (
	"encoding/json"
	"math"
	"reflect"
	"strings"
	"testing"
)

const correctFixture = "{\n\t\"name\": \"\",\n\t\"version\": \"\",\n\t\"description\": \"\",\n\t\"licenses\": \"\",\n\t\"licenseFile\": \"none\",\n\t\"licenseText\": \"none\",\n\t\"licenseModified\": \"no\"\n}\n"
const brokenFixture = "{\n\t\"name\": \"\",\n\t'version': \"\",\n\t\"description\": \"\",\n\t\"licenses\": \"\"\n\t\"licenseFile\": \"none\",\n\t\"licenseModified\": \"no\"\n"

func TestDecodeJSONValue(t *testing.T) {
	v := DecodeJSONValue([]byte(correctFixture))
	o := v.Data.(*Object)
	if len(correctFixture) != 143 || len(o.OwnKeys()) != 7 {
		t.Fatal(len(correctFixture), o.OwnKeys())
	}
	x, _ := o.Get("licenseModified")
	if x.Data != "no" {
		t.Fatal(x)
	}
	for _, input := range []string{brokenFixture, `{"a":1} x`, "\xef\xbb\xbf" + correctFixture} {
		v := DecodeJSONValue([]byte(input))
		o := v.Data.(*Object)
		name, _ := o.Get("name")
		if name.Data != "SyntaxError" {
			t.Fatal(name)
		}
		if input == brokenFixture {
			p, _ := o.Get("position")
			if p.Data != float64(16) {
				t.Fatal(p)
			}
		}
	}
	for _, tc := range []struct {
		s    string
		want Value
	}{{"false", NewValue(false)}, {"42", NewValue(42)}, {"null", NewValue(nil)}} {
		if got := DecodeJSONValue([]byte(tc.s)); !reflect.DeepEqual(got, tc.want) {
			t.Fatal(got)
		}
	}
}

func TestDecodeToken(t *testing.T) {
	for _, tc := range []struct {
		input  string
		keys   []string
		values []any
	}{
		{correctFixture, []string{"name", "version", "description", "licenses", "licenseFile", "licenseText", "licenseModified"}, []any{"", "", "", "", "none", "none", "no"}},
		{`{"a":1,"b":2,"a":3}`, []string{"a", "b"}, []any{float64(3), float64(2)}},
	} {
		d := json.NewDecoder(strings.NewReader(tc.input))
		d.UseNumber()
		v, err := decodeToken(d)
		if err != nil {
			t.Fatal(err)
		}
		o := v.Data.(*Object)
		if !reflect.DeepEqual(o.OwnKeys(), tc.keys) {
			t.Fatal(o.OwnKeys())
		}
		for i, k := range tc.keys {
			x, _ := o.Get(k)
			if x.Data != tc.values[i] {
				t.Fatal(k, x)
			}
		}
	}
	d := json.NewDecoder(strings.NewReader(`["x",false,null]`))
	d.UseNumber()
	v, err := decodeToken(d)
	if err != nil || !reflect.DeepEqual(v.Data, []Value{NewValue("x"), NewValue(false), NewValue(nil)}) {
		t.Fatal(v, err)
	}
}

func TestDecodeNumber(t *testing.T) {
	for _, tc := range []struct {
		s    string
		want float64
	}{{"42", 42}, {"9007199254740993", 9007199254740992}, {"1e400", math.Inf(1)}, {"-0", math.Copysign(0, -1)}} {
		v := decodeNumber(tc.s)
		n := v.Data.(float64)
		if n != tc.want || math.Signbit(n) != math.Signbit(tc.want) {
			t.Fatalf("%s: %v", tc.s, n)
		}
	}
}
