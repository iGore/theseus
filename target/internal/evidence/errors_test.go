package evidence

import (
	"errors"
	"syscall"
	"testing"
)

func TestFSFailure(t *testing.T) {
	for _, c := range []struct {
		op, path string
		err      error
		want     string
	}{{"open", "/audit/desk/node_modules/d/LICENSE", syscall.EACCES, "Error: EACCES: permission denied, open '/audit/desk/node_modules/d/LICENSE'"}, {"read", "", syscall.EISDIR, "Error: EISDIR: illegal operation on a directory, read"}} {
		e := FSFailure(c.op, c.path, c.err)
		if e.Error() != c.want || !errors.Is(e, c.err) {
			t.Fatal(e)
		}
	}
}
func TestTypeFailure(t *testing.T) {
	for _, m := range []string{"str.replace is not a function", "json.readme.toLowerCase is not a function"} {
		e := TypeFailure(m)
		if e.Error() != "TypeError: "+m {
			t.Fatal(e)
		}
		var f *FatalError
		if !errors.As(e, &f) {
			t.Fatal(e)
		}
	}
}
