package installed

import (
	"math"
	"testing"
)

func TestCloneOptions(t *testing.T) {
	n := -1.0
	v := CloneOptions(Options{Depth: &n, Dev: true})
	if *v.Depth != 0 || !v.Dev || n != -1 {
		t.Fatal(v)
	}
	u := CloneOptions(Options{})
	if u.Depth == nil || !math.IsInf(*u.Depth, 1) {
		t.Fatal(u)
	}
}
