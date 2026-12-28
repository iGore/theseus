package policy

import (
	"errors"
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
	"theseus/license-checker/internal/selection"
)

func TestPolicySourceAssertions(t *testing.T) {
	const complete = "MIT;ISC;MIT;BSD-3-Clause;BSD;Apache-2.0;BSD-2-Clause;Apache*;BSD*;CC-BY-3.0;Unlicense;CC0-1.0;The MIT License;AFLv2.1,BSD;Public Domain;Custom: http://i.imgur.com/goJdO.png;WTFPL*;Apache License, Version 2.0;WTFPL;(MIT AND CC-BY-3.0);Custom: https://github.com/substack/node-browserify;BSD-3-Clause OR MIT;(WTFPL OR MIT)"
	for _, c := range []struct {
		name, fail, allow string
		licenses          []string
		status            int
	}{
		{"TC003", "", "MIT; ISC", []string{"BSD"}, 1}, {"TC004", "", "ISC", []string{"MIT"}, 1}, {"TC005", "", complete, []string{"MIT", "ISC", "Apache License, Version 2.0"}, 0},
		{"TC006", "Apache License, Version 2.0", "", []string{"Apache License, Version 2.0"}, 1}, {"TC007", "MIT; ISC", "", []string{"MIT"}, 1}, {"TC008", "ISC", "", []string{"ISC"}, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			set := records.NewSet()
			for i, s := range c.licenses {
				row := jsvalue.NewObject()
				row.Set("licenses", jsvalue.String(s))
				set.Set(string(rune('a'+i)), row)
			}
			pending := errors.New("pending")
			result := selection.Result{Records: set, Pending: pending}
			diagnostic, err := Prepare(c.fail, c.allow).Check(result.Records)
			if err != nil {
				t.Fatal(err)
			}
			status := 0
			delivered := false
			if diagnostic != "" {
				status = 1
			} else {
				selection.Deliver(result, func(error) {}, func(e error, s *records.Set) {
					delivered = true
					if e != pending || s != set {
						t.Fatal("identity")
					}
				})
			}
			if status != c.status || delivered != (status == 0) {
				t.Fatal(status, diagnostic, delivered)
			}
		})
	}
}
