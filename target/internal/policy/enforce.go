package policy

import "theseus/license-checker/internal/selection"

func Enforce(selected selection.Outcome, prepared Prepared) (selection.Outcome, *Rejection, error) {
	for _, record := range selected.Table.Records {
		v := LicenseValue(record)
		for _, token := range prepared.Deny {
			if DenyMatches(v, token) {
				return selected, &Rejection{Status: 1, Diagnostic: DenyDiagnostic(v)}, nil
			}
		}
	}
	r, err := FirstAllowFailure(selected.Table, prepared.Allow)
	return selected, r, err
}
