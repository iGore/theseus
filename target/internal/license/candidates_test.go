package license

import (
	"reflect"
	"testing"
)

func TestCandidateNames(t *testing.T) {
	for _, tc := range []struct{ in, want []string }{{[]string{"COPYING", "LICENSE"}, []string{"LICENSE", "COPYING"}}, {[]string{"README.md", "package.json"}, []string{"README.md"}}, {[]string{"COPYING", "LICENCE.txt", "LICENSE-MIT", "LICENSE", "README.md", "license-other.txt", "LICENCE-APACHE", "unrelated"}, []string{"LICENSE", "LICENSE-MIT", "LICENCE.txt", "LICENCE-APACHE", "COPYING", "README.md"}}} {
		got := CandidateNames(tc.in)
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%v: %v", tc.in, got)
		}
	}
}
func TestCandidateStem(t *testing.T) {
	for _, c := range []struct{ in, out string }{{"LICENCE.txt", "LICENCE"}, {"dir/README.md", "README"}, {".gitignore", ".gitignore"}, {"LICENSE.tar.gz", "LICENSE.tar"}, {"dir/..", ".."}} {
		if s := CandidateStem(c.in); s != c.out {
			t.Errorf("%q: %q", c.in, s)
		}
	}
}
func TestCandidateBucket(t *testing.T) {
	for _, c := range []struct {
		s string
		b int
	}{{"LICENSE", 0}, {"license-mit", 1}, {"LICENCE", 2}, {"LICENCE-APACHE", 3}, {"COPYING", 4}, {"README", 5}, {"LICENSE-A.B", -1}} {
		if b := CandidateBucket(c.s); b != c.b {
			t.Errorf("%q: %d", c.s, b)
		}
	}
}
func TestCandidatesSelect(t *testing.T) {
	c := NewCandidates()
	cases := []struct{ in, out []string }{{[]string{}, []string{}}, {[]string{".gitignore", ".travis.yml", "TODO"}, []string{}}, {[]string{"LICENSE", ".gitignore", "src"}, []string{"LICENSE"}}, {[]string{"COPYING", ".gitignore", "LICENCE", "LICENSE", "src", "README"}, []string{"LICENSE", "LICENCE", "COPYING", "README"}}, {[]string{"LICENCE.txt", ".gitignore", "src"}, []string{"LICENCE.txt"}}, {[]string{"LiCeNcE", ".gitignore", "src"}, []string{"LiCeNcE"}}, {[]string{"LICENSE", ".gitignore", "LICENSE-MIT", "src"}, []string{"LICENSE", "LICENSE-MIT"}}, {[]string{"license-foobar.txt", ".gitignore", "LICENSE-MIT"}, []string{"license-foobar.txt"}}, {[]string{"COPYING", "LICENCE.txt", "LICENSE-MIT", "LICENSE", "README.md", "license-other.txt", "LICENCE-APACHE", "unrelated"}, []string{"LICENSE", "LICENSE-MIT", "LICENCE.txt", "LICENCE-APACHE", "COPYING", "README.md"}}, {[]string{"LICENSE", "COPYING", "package.json"}, []string{"LICENSE", "COPYING"}}}
	for _, cse := range cases {
		if got := c.Select(cse.in); !reflect.DeepEqual(got, cse.out) {
			t.Errorf("%v: %v", cse.in, got)
		}
	}
}
