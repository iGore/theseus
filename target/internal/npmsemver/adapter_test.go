package npmsemver

import "testing"

func TestGrammar(t *testing.T) {
	a := New()
	for _, x := range []struct {
		v, r string
		want bool
	}{{"0.2.9", "^0.2.3", true}, {"0.3.0", "^0.2.3", false}, {"0.0.4", "^0.0.3", false}, {"1.2.9", "~1.2.3", true}, {"1.3.0", "~1.2.3", false}, {"1.4.5", "1.2 - 1.4.5", true}, {"1.4.6", "1.2 - 1.4.5", false}, {"1.9.0", "1.x", true}, {"2.0.0", "1.x", false}, {"2.0.1", "1.x || >=2.0.0", true}, {"1.2.3-beta.2", ">=1.2.3-beta.1 <2", true}, {"1.3.0-beta.1", ">=1.2.3-beta.1 <2", false}, {"1.2.3-beta.1", "*", false}, {"1.2.3+build", "", true}, {"1.2.3", "<=1.2", true}, {"1.3.0", ">1.2", true}, {"0.9.0", "<1", true}} {
		if got := a.Satisfies(x.v, x.r); got != x.want {
			t.Errorf("%s %s = %v", x.v, x.r, got)
		}
	}
	for _, r := range []string{"!=1", "=>1", "=<1", "1,2", "latest", "https://example/a", "npm:foo@1"} {
		if a.ValidRange(r) {
			t.Errorf("accepted %q", r)
		}
	}
	for _, x := range []struct{ in, want string }{{" = v01.02.003beta+abc", "1.2.3-beta"}, {"v1.2.3", "1.2.3"}, {"1.2", ""}, {"1.2.3.4", ""}} {
		if got := a.Clean(x.in); got != x.want {
			t.Errorf("Clean(%q)=%q want %q", x.in, got, x.want)
		}
	}
}
func FuzzAdapter(f *testing.F) {
	for _, s := range []string{"^0.2.3", ">=1.2.3-beta.1 <2", "*", "1.2 - 3", "||"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, r string) {
		a := New()
		_ = a.ValidRange(r)
		_ = a.Satisfies("1.2.3", r)
		_ = a.Clean(r)
	})
}
