package argv

import (
	"bytes"
	"math"
	"testing"
	"theseus/license-checker/internal/diag"
	"theseus/license-checker/internal/jsvalue"
)

func TestParse(t *testing.T) {
	var out, err bytes.Buffer
	con := diag.NewConsole(&out, &err, diag.Profile{Depth: -1})
	p := NewParser("/scan", nil, jsvalue.NewValue(false), con.Error)
	o := p.Parse([]string{"node", "cmd"})
	if err.String() != "[Object] [Object] [Array] 2\nparse [] {} []\n" || out.Len() != 0 {
		t.Fatalf("%q %q", out.String(), err.String())
	}
	for _, tt := range []struct {
		k string
		v any
	}{{"color", false}, {"start", "/scan"}, {"relativeLicensePath", false}, {"direct", math.Inf(1)}} {
		v, _ := o.Get(tt.k)
		if v != jsvalue.NewValue(tt.v) {
			t.Fatalf("%s %v", tt.k, v)
		}
	}
	p = NewParser("/fixture", nil, jsvalue.NewValue(false), nil)
	o = p.Parse([]string{"/node", "/runner", "./tests/test.js", "--customPath", "./customFormatExample.json"})
	if v, _ := o.Get("customPath"); v != jsvalue.NewValue("/fixture/customFormatExample.json") {
		t.Fatal(v)
	}
}

func TestHas(t *testing.T) {
	p := NewParser("/scan", nil, jsvalue.NewValue(false), nil)
	for _, tt := range []struct {
		args []string
		want bool
	}{
		{[]string{"node", "cmd", "--out", "--json"}, true},
		{[]string{"node", "cmd", "--j"}, false},
		{[]string{"node", "cmd", "--no-json"}, true},
		{[]string{"node", "cmd", "--", "--json"}, true},
	} {
		p.ProcessArgs = tt.args
		if got := p.Has("json"); got != tt.want {
			t.Fatalf("%v %v", tt.args, got)
		}
	}
}

func TestArgvString(t *testing.T) {
	if got := ArgvString([]string{"-hv=false", "pos", "---", "--json"}); got != `"-hv=false" "pos" "---" "--json"` {
		t.Fatal(got)
	}
	if got := ArgvString([]string{}); got != "" {
		t.Fatal(got)
	}
}
