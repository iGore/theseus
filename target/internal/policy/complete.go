package policy

import (
	"theseus/license-checker/internal/records"
	"theseus/license-checker/internal/selection"
)

func CompletePolicy(out selection.Outcome, debug func(error), callback func(error, *records.Table)) {
	if out.CallbackErr != nil {
		debug(out.CallbackErr)
	}
	callback(out.CallbackErr, out.Table)
}
