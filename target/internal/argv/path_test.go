package argv

import (
	"errors"
	"testing"
)

func TestResolvePath(t *testing.T) {
	for _, tt := range []struct{ v, c, h, w string }{
		{"~/licenses", "/scan", "/home/analyst", "/home/analyst/licenses"},
		{"", "/scan", "", "/scan"}, {"~", "/scan", "/home/analyst", "/scan/~"},
		{"/absolute", "/scan", "", "/absolute"},
		{"~//absolute", "/scan", "/home/analyst", "/absolute"},
	} {
		if got := ResolvePath(tt.v, tt.c, tt.h); got != tt.w {
			t.Fatalf("%q != %q", got, tt.w)
		}
	}
}

func TestHome(t *testing.T) {
	calls := 0
	home := Home(func() (string, error) { calls++; return "/home/analyst", nil }, nil)
	if home() != "/home/analyst" || home() != "/home/analyst" || calls != 1 {
		t.Fatal("native home not memoized")
	}
	fallback := Home(nil, map[string]string{"HOME": "/Users/a"})
	if fallback() != "/Users/a" {
		t.Fatal("missing native fallback")
	}
	fail := Home(func() (string, error) { return "", errors.New("native failure") }, map[string]string{"HOME": "/Users/a"})
	defer func() {
		if recover() == nil {
			t.Fatal("native failure must propagate")
		}
	}()
	fail()
}

func TestHomeAbsentNativeFallback(t *testing.T) {
	for _, tt := range []struct {
		env  map[string]string
		want string
	}{
		{map[string]string{"LOGNAME": "alice", "USER": "bob"}, "/Users/alice"},
		{map[string]string{"USER": "bob"}, "/Users/bob"},
		{map[string]string{}, ""},
	} {
		f := Home(nil, tt.env)
		if got := f(); got != tt.want || f() != tt.want {
			t.Fatalf("%v: %q", tt.env, got)
		}
	}
}
