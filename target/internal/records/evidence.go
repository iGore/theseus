package records

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/license"
	"theseus/license-checker/internal/npmgraph"
)

type EvidenceResult struct{ License, LicenseFile, LicenseText string }

type Candidates interface{ Select([]string) []string }
type Options struct {
	Format                                jsvalue.Value
	Unknown, CSV, Production, Development bool
	BasePath                              string
	FS                                    EvidenceFS
	Classifier                            Classifier
	Candidates                            Candidates
}

type OSEvidenceFS struct{}

func (OSEvidenceFS) Exists(path string) bool              { _, err := os.Stat(path); return err == nil }
func (OSEvidenceFS) ReadFile(path string) ([]byte, error) { return os.ReadFile(path) }
func (OSEvidenceFS) ReadDir(path string) ([]string, error) {
	scanError := func(err error) error {
		var pe *os.PathError
		if errors.As(err, &pe) {
			return &os.PathError{Op: "scandir", Path: path, Err: pe.Err}
		}
		return &os.PathError{Op: "scandir", Path: path, Err: err}
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, scanError(err)
	}
	defer f.Close()
	entries, err := f.ReadDir(-1)
	if err != nil {
		return nil, scanError(err)
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names, nil
}
func (OSEvidenceFS) Lstat(path string) (os.FileInfo, error) { return os.Lstat(path) }

func ApplyLicenseCandidate(record *Record, node *npmgraph.Node, candidate string, index int, options Options, fs EvidenceFS) error {
	path := filepath.Join(jsvalue.ToString(nodeValue(node, "path")), candidate)
	info, err := fs.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return nil
	}
	var current any
	for _, f := range record.Fields {
		if f.Key == "licenses" {
			current = f.Value
			break
		}
	}
	v := jsvalue.NewValue(current)
	if a, ok := current.([]any); ok {
		v = arrayValue(a)
	}
	content := ""
	read := func() error {
		data, e := fs.ReadFile(path)
		if e == nil {
			content = string(data)
		}
		return e
	}
	if EligibleForFileGuess(v) {
		if err := read(); err != nil {
			return err
		}
		result, err := options.Classifier.Classify(jsvalue.NewValue(content))
		if err != nil {
			return err
		}
		setRecordField(record, "licenses", recordValue(result))
	}
	if index != 0 {
		return nil
	}
	included, err := IncludeField(options.Format, "licenseFile")
	if err != nil {
		return err
	}
	if included {
		setRecordField(record, "licenseFile", RelativeEvidence(path, options.BasePath))
	}
	if !jsvalue.Truthy(options.Format) {
		return nil
	}
	included, err = IncludeField(options.Format, "licenseText")
	if err != nil {
		return err
	}
	if included {
		if content == "" {
			if err := read(); err != nil {
				return err
			}
		}
		setRecordField(record, "licenseText", FormatLicenseText(content, options.CSV))
	}
	included, err = IncludeField(options.Format, "copyright")
	if err != nil {
		return err
	}
	if included {
		if content == "" {
			if err := read(); err != nil {
				return err
			}
		}
		if c := FormatCopyright(content); c != "" {
			setRecordField(record, "copyright", c)
		}
	}
	return nil
}

func ApplyLicenseFiles(record *Record, node *npmgraph.Node, names []string, options Options, fs EvidenceFS, candidates Candidates) error {
	for i, candidate := range candidates.Select(names) {
		if err := ApplyLicenseCandidate(record, node, candidate, i, options, fs); err != nil {
			return err
		}
	}
	return nil
}

func RelativeEvidence(path, base string) string {
	if base == "" {
		return path
	}
	r, err := filepath.Rel(base, path)
	if err != nil {
		return path
	}
	return r
}

func FormatLicenseText(content string, csv bool) string {
	if csv {
		content = strings.ReplaceAll(content, "\"", "'")
		content = strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ").Replace(content)
	}
	return strings.TrimSpace(content)
}

func FormatCopyright(content string) string {
	content = strings.ReplaceAll(content, "\r\n", "\n")
	var first string
	count := 0
	for _, p := range strings.Split(content, "\n\n") {
		if len(p) < 9 || !strings.HasPrefix(p[1:], "opyright") || strings.HasPrefix(p[1:], "opyright notice") || strings.HasPrefix(p[1:], "opyright and related rights") {
			continue
		}
		if count == 0 {
			first = p
			count = 1
		} else if p != first {
			count++
		}
	}
	if count == 0 {
		return ""
	}
	result := strings.TrimSpace(strings.ReplaceAll(first, "\n", ". "))
	if count > 1 {
		result += "*"
	}
	return result
}

func classifyEvidence(c *license.Classifier, text string) string {
	if c == nil {
		return license.ClassifyEvidence(text)
	}
	v, _ := c.Classify(jsvalue.NewValue(text))
	if v.Kind == jsvalue.String {
		return v.Data.(string)
	}
	return ""
}
func Evidence(dir string) EvidenceResult { return evidenceWithStages(dir, nil, nil) }
func evidenceWithStages(dir string, c *license.Classifier, selector *license.Candidates) EvidenceResult {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return EvidenceResult{}
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	var result EvidenceResult
	if selector == nil {
		selector = license.NewCandidates()
	}
	for i, name := range selector.Select(names) {
		p := filepath.Join(dir, name)
		info, err := os.Lstat(p)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		if i == 0 {
			result.LicenseFile = p
			result.LicenseText = strings.TrimSpace(string(data))
		}
		if result.License == "" || strings.Contains(result.License, "UNKNOWN") || strings.HasPrefix(result.License, "Custom:") {
			result.License = classifyEvidence(c, string(data))
		}
	}
	return result
}
