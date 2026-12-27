package policy

import "theseus/license-checker/internal/records"

type Rejection struct {
	Status     int
	Diagnostic string
}

func FirstAllowFailure(table *records.Table, tokens []string) (*Rejection, error) {
	if len(tokens) == 0 {
		return nil, nil
	}
	for _, record := range table.Records {
		v := LicenseValue(record)
		matched := false
		for _, token := range tokens {
			ok, err := AllowMatches(v, token)
			if err != nil {
				return nil, err
			}
			if ok {
				matched = true
				break
			}
		}
		if !matched {
			return &Rejection{Status: 1, Diagnostic: AllowDiagnostic(record.ID, v)}, nil
		}
	}
	return nil, nil
}
