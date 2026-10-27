package args

import (
	"reflect"
	"strings"
	"testing"
)

func FuzzRawDeterminism(f *testing.F) {
	for _, s := range []string{"--json false -- --csv", "-hv --x=1000 --x=null", "--out ~/a --no-no-direct", "--customFormat={}"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		argv := append([]string{"node", "tool"}, strings.Fields(s)...)
		before := append([]string{}, argv...)
		p := New(Context{CWD: "/work", Home: "/u"})
		a, e := p.Raw(argv)
		b, e2 := p.Raw(argv)
		if (e == nil) != (e2 == nil) {
			t.Fatal("error nondeterminism")
		}
		if !reflect.DeepEqual(argv, before) || !reflect.DeepEqual(a.Cooked, b.Cooked) || !reflect.DeepEqual(a.Original, b.Original) || !reflect.DeepEqual(a.Remain, b.Remain) {
			t.Fatal("nondeterminism/mutation")
		}
	})
}
