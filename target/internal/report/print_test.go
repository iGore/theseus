package report

import "testing"

func TestPrint(t *testing.T) {
	var calls []string
	err := Print([]any{&TreeObject{}}, func(s string) { calls = append(calls, s) })
	if err != nil || len(calls) != 1 || calls[0] != "└─ 0\n" {
		t.Fatal(calls, err)
	}
	calls = nil
	err = Print(&TreeObject{Properties: []TreeProperty{{"hasOwnProperty", "shadow"}}}, func(s string) { calls = append(calls, s) })
	if err == nil || len(calls) != 0 {
		t.Fatal(calls, err)
	}
}
