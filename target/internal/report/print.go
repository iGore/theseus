package report

import "theseus/license-checker/internal/jsvalue"

func Print(v jsvalue.Value, log func(string)) error {
	s, e := AsTree(v)
	if e != nil {
		return e
	}
	log(s)
	return nil
}
