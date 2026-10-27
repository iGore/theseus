package orderedjson

import (
	"math"
	"reflect"
	"testing"

	"theseus.local/licensechecker/model"
)

func TestDecodeTypesAndOrder(t *testing.T) {
	v, err := DecodeJSON([]byte(`{"10":"ten","2":"two","z":1,"a":[true,null,{"x":2}],"z":3,"__proto__":{"safe":true},"01":0,"4294967295":0,"4294967294":0,"-0":0}`))
	if err != nil {
		t.Fatal(err)
	}
	o := v.Object()
	want := []string{"2", "10", "4294967294", "z", "a", "__proto__", "01", "4294967295", "-0"}
	if !reflect.DeepEqual(o.Keys(), want) {
		t.Fatalf("keys %q want %q", o.Keys(), want)
	}
	if o.Get("z").Number() != 3 || o.Get("a").Array().Elements[1].Kind() != model.NullKind {
		t.Fatal("nested/duplicate values")
	}
	if _, ok := o.Lookup("__proto__"); !ok {
		t.Fatal("lost own proto data")
	}
	for _, tt := range []struct {
		in   string
		kind model.Kind
	}{
		{"null", model.NullKind}, {"false", model.BoolKind}, {"0", model.NumberKind}, {`"abc"`, model.StringKind}, {"[]", model.ArrayKind}, {"{}", model.ObjectKind},
	} {
		t.Run(tt.in, func(t *testing.T) {
			v, e := DecodeJSON([]byte(tt.in))
			if e != nil || v.Kind() != tt.kind {
				t.Fatalf("%v %v", v, e)
			}
		})
	}
}

func TestDecodeInvalid(t *testing.T) {
	for _, s := range []string{"", " ", "{}{}", "null x", "[1,]", "{\"x\":}", "\xef\xbb\xbf{}", `"\x20"`, `"unterminated`, "01", "+1", "NaN", "[", "{", "true false"} {
		if _, err := DecodeJSON([]byte(s)); err == nil {
			t.Errorf("accepted %q", s)
		}
	}
	if _, err := DecodeJSON([]byte(" \r\n\t[1] \n")); err != nil {
		t.Fatal(err)
	}
}

func TestDecodeNumbers(t *testing.T) {
	for _, tt := range []struct {
		in   string
		want float64
	}{{"-0", math.Copysign(0, -1)}, {"9007199254740993", 9007199254740992}, {"1e400", math.Inf(1)}, {"-1e400", math.Inf(-1)}, {"1e-4000", 0}} {
		v, e := DecodeJSON([]byte(tt.in))
		if e != nil || v.Number() != tt.want || math.Signbit(v.Number()) != math.Signbit(tt.want) {
			t.Fatalf("%s %v %v", tt.in, v.Number(), e)
		}
	}
}

func TestDecodeUTF16AndInvalidUTF8(t *testing.T) {
	for _, tt := range []struct {
		in   string
		want []uint16
	}{
		{`"\ud800\udc00\ud800x\udfff"`, []uint16{0xd800, 0xdc00, 0xd800, 'x', 0xdfff}},
		{`"😀"`, []uint16{0xd83d, 0xde00}},
		{`"\b\f\n\r\t\\\/\""`, []uint16{'\b', '\f', '\n', '\r', '\t', '\\', '/', '"'}},
		{"\"\xe2\x82\"", []uint16{0xfffd}},
		{"\"\xe2\x82x\xff\xff\"", []uint16{0xfffd, 'x', 0xfffd, 0xfffd}},
		{"\"\xed\xa0\x80\"", []uint16{0xfffd, 0xfffd, 0xfffd}},
	} {
		v, e := DecodeJSON([]byte(tt.in))
		if e != nil || !reflect.DeepEqual(v.JSString().Units(), tt.want) {
			t.Fatalf("%q %x want %x err %v", tt.in, v.JSString().Units(), tt.want, e)
		}
	}
	v, e := DecodeJSON([]byte(`{"\ud800":1,"\ud801":2,"�":3}`))
	if e != nil {
		t.Fatal(e)
	}
	if got := v.Object().Keys(); !reflect.DeepEqual(got, []string{"\xed\xa0\x80", "\xed\xa0\x81", "�"}) {
		t.Fatalf("surrogate keys collapsed: %q", got)
	}
}

func FuzzDecodeJSON(f *testing.F) {
	for _, s := range []string{`{"x":[null,true,1,"\ud800"]}`, "0", "[]", "{}", "[", "\"\xe2\x82\""} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		v, e := DecodeJSON(b)
		if e == nil && v.Kind() == model.UndefinedKind {
			t.Fatal("JSON cannot yield undefined")
		}
	})
}
