package report

import (
	"fmt"
	"strings"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func MarkdownRecord(record records.Record, format jsvalue.Value) (string, error) {
	if record.IsNull {
		return "", fmt.Errorf("TypeError: Cannot read properties of null (reading 'repository')")
	}
	repo, err := concatValue(recordValue(record, "repository"))
	if err != nil {
		return "", err
	}
	keys := formatKeys(format)
	if len(keys) == 0 {
		license, err := concatValue(recordValue(record, "licenses"))
		if err != nil {
			return "", err
		}
		return "[" + record.ID + "](" + repo + ") - " + license, nil
	}
	lines := []string{" - **[" + record.ID + "](" + repo + ")**"}
	for _, key := range keys {
		value, err := concatValue(recordValue(record, key))
		if err != nil {
			return "", err
		}
		lines = append(lines, "    - "+key+": "+value)
	}
	return strings.Join(lines, "\n"), nil
}

func AsMarkDown(table *records.Table, format jsvalue.Value) (string, error) {
	if table == nil {
		return "", fmt.Errorf("TypeError: Cannot convert undefined or null to object")
	}
	lines := make([]string, 0, len(table.Records))
	for _, r := range table.Records {
		line, err := MarkdownRecord(r, format)
		if err != nil {
			return "", err
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n"), nil
}
