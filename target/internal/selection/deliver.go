package selection

import "theseus/license-checker/internal/records"

func Deliver(result Result, logError func(error), callback func(error, *records.Set)) {
	if result.Pending != nil {
		logError(result.Pending)
	}
	callback(result.Pending, result.Records)
}
