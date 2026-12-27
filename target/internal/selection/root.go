package selection

import "theseus/license-checker/internal/records"

// SelectRoot selects the sole unfiltered record without changing its fields.
func SelectRoot(r records.Record) records.Record { return r }
