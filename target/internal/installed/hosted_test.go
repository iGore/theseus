package installed

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
)

func TestHostedCompleteTemplateContent(t *testing.T) {
	pairs := []string{}
	for _, x := range hostDefaults {
		pairs = append(pairs, x[0]+"\x00"+x[1])
	}
	if len(hostDefaults) != 8 || fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(pairs, "\x00")))) != "9a1ce0543abbb417c89e9206e3beeb4b6274857aef04e77bd30d8e9605273da4" {
		t.Fatal("default template content")
	}
	pairs = nil
	for _, x := range hostOverrides {
		pairs = append(pairs, strings.Join(x[:], "\x00"))
	}
	if len(hostOverrides) != 15 || fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(pairs, "\x00")))) != "640da098bce2f0baa85170cc3ac36efcc8bf6919a56bdcf371819dfbdc55ee89" {
		t.Fatal("override template content")
	}
}

func TestHostedForms(t *testing.T) {
	for _, x := range []struct{ in, out, docs, bugs string }{{"user/repo", "git+https://github.com/user/repo.git", "https://github.com/user/repo#readme", "https://github.com/user/repo/issues"}, {"bitbucket:user/repo#branch", "git+https://bitbucket.org/user/repo.git#branch", "https://bitbucket.org/user/repo/src/branch#readme", ""}, {"gitlab:user/repo", "git+https://gitlab.com/user/repo.git", "https://gitlab.com/user/repo#README", "https://gitlab.com/user/repo/issues"}, {"gist:abcd", "git+https://gist.github.com/abcd.git", "https://gist.github.com/abcd", "https://gist.github.com/abcd"}, {"git@github.com:user/repo.git", "git+ssh://git@github.com/user/repo.git", "https://github.com/user/repo#readme", "https://github.com/user/repo/issues"}, {"https://github.com/user/repo.git", "git+https://github.com/user/repo.git", "https://github.com/user/repo#readme", "https://github.com/user/repo/issues"}} {
		h := host(x.in)
		if h == nil {
			t.Fatal(x.in)
		}
		if h.value(true) != x.out || h.docs() != x.docs || h.bugs() != x.bugs {
			t.Errorf("%s got %s %s %s", x.in, h.value(true), h.docs(), h.bugs())
		}
	}
	for _, s := range []string{"not-a-host", "file:../local", "https://example.com/u/p", "http://gitlab.com/u/p"} {
		if host(s) != nil {
			t.Errorf("accepted %s", s)
		}
	}
}
