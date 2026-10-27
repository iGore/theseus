package nodepath

import (
	"testing"
)

func TestPOSIX(t *testing.T) {
	for _, x := range []struct{ got, want string }{{Basename("/a/b/"), "b"}, {Basename("/"), ""}, {Extname(".profile"), ""}, {Extname(".."), ""}, {Extname("a."), "."}, {Dirname(""), "."}, {Resolve("/cwd", "one", "/absolute", "two"), "/absolute/two"}, {Relative("/cwd", "a", "a"), ""}, {Join("base", "../scope/p"), "scope/p"}} {
		if x.got != x.want {
			t.Errorf("%q != %q", x.got, x.want)
		}
	}
}

func TestLexicalSpellingAndTrailingSeparators(t *testing.T) {
	for _, x := range []struct{ got, want string }{
		{Dirname("/a/b/../c"), "/a/b/.."}, {Dirname("a//b/c/"), "a//b"},
		{Dirname("///"), "/"}, {Dirname("//a"), "//"}, {Dirname("a"), "."},
		{Join("a", "b/"), "a/b/"}, {Join("a/", ""), "a/"}, {Join(".", "./"), "./"},
		{Join("", ""), "."}, {Join("/", "a", "..", "/"), "/"},
		{Resolve("/snapshot", "", "a/"), "/snapshot/a"}, {Relative("/snapshot", "a", "b"), "../b"},
		{Extname(".hidden.ext"), ".ext"}, {Extname("a.."), "."},
	} {
		if x.got != x.want {
			t.Errorf("got %q want %q", x.got, x.want)
		}
	}
}
