package policy

import (
	"reflect"
	"testing"
)

func TestPrepare(t *testing.T) {
	for _, c := range []struct {
		f, a string
		want Lists
	}{
		{"MIT;ISC", "", Lists{[]string{"MIT", "ISC"}, []string{}}}, {"MIT", "ISC", Lists{[]string{"MIT"}, []string{}}}, {"", "ISC", Lists{[]string{}, []string{"ISC"}}}, {"", " ; ", Lists{[]string{}, []string{}}},
	} {
		if got := Prepare(c.f, c.a); !reflect.DeepEqual(got, c.want) {
			t.Fatalf("%#v != %#v", got, c.want)
		}
	}
}
