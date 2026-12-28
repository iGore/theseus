package report

import (
	"testing"
	"theseus/license-checker/internal/jsvalue"
)

func TestPrint(t *testing.T) {
	for _, tc := range []struct {
		v    jsvalue.Value
		want string
	}{{jsvalue.Array([]jsvalue.Value{jsvalue.ObjectValue(jsvalue.NewObject())}), "└─ 0\n"}, {jsvalue.ObjectValue(jsvalue.NewObject()), ""}} {
		var logs []string
		e := Print(tc.v, func(s string) { logs = append(logs, s) })
		if e != nil || len(logs) != 1 || logs[0] != tc.want {
			t.Fatalf("%q %v", logs, e)
		}
	}
}
