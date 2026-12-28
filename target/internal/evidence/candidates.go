package evidence

import (
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"theseus/license-checker/internal/jsvalue"
)

var lanePatterns = []*regexp.Regexp{regexp.MustCompile(`^LICENSE$`), regexp.MustCompile(`^LICENSE-\w+$`), regexp.MustCompile(`^LICENCE$`), regexp.MustCompile(`^LICENCE-\w+$`), regexp.MustCompile(`^COPYING$`), regexp.MustCompile(`^README$`)}

func nodeExt(name string) string {
	b := path.Base(name)
	if strings.HasPrefix(b, ".") && !strings.Contains(b[1:], ".") {
		return ""
	}
	return path.Ext(b)
}
func LicenseFiles(entries []string) []string {
	slots := make([]string, len(lanePatterns))
	used := make([]bool, len(lanePatterns))
	for _, name := range entries {
		base := path.Base(name)
		base = strings.ToUpper(strings.TrimSuffix(base, nodeExt(name)))
		for i, r := range lanePatterns {
			if !used[i] && r.MatchString(base) {
				slots[i] = name
				used[i] = true
				break
			}
		}
	}
	out := []string{}
	for i, s := range slots {
		if used[i] {
			out = append(out, s)
		}
	}
	return out
}

func ShouldReclassify(v jsvalue.Value) (bool, error) {
	if !jsvalue.Truthy(v) {
		return true, nil
	}
	n, e := jsvalue.IndexOf(v, jsvalue.String("UNKNOWN"))
	if e != nil {
		return false, e
	}
	if n >= 0 {
		return true, nil
	}
	n, e = jsvalue.IndexOf(v, jsvalue.String("Custom:"))
	return n == 0, e
}

type Input struct {
	Package  *jsvalue.Object
	Root     string
	Relative bool
	CSV      bool
	Custom   bool
	Include  func(string) bool
}

func (in Input) includes(key string) bool { return in.Include == nil || in.Include(key) }
func ProcessCandidates(fs FS, candidates []string, input Input, fields *jsvalue.Object) error {
	v, _ := input.Package.Get("path")
	dir := jsvalue.ToString(v)
	for i, name := range candidates {
		p := filepath.Join(dir, name)
		info, err := fs.Lstat(p)
		if err != nil {
			return FSFailure("lstat", p, err)
		}
		if !info.Mode().IsRegular() {
			continue
		}
		content := ""
		read := func() (string, error) {
			if content != "" {
				return content, nil
			}
			b, e := fs.ReadFile(p)
			if e != nil {
				return "", readFailure(p, e)
			}
			content = string(b)
			return content, nil
		}
		licenses, _ := fields.Get("licenses")
		do, err := ShouldReclassify(licenses)
		if err != nil {
			return err
		}
		if do {
			s, e := read()
			if e != nil {
				return e
			}
			v, e := Classify(jsvalue.String(s))
			if e != nil {
				return e
			}
			fields.Set("licenses", v)
		}
		if i != 0 {
			continue
		}
		if input.includes("licenseFile") {
			fields.Set("licenseFile", jsvalue.String(EvidencePath(input.Root, p, input.Relative)))
		}
		if input.Custom && input.includes("licenseText") {
			s, e := read()
			if e != nil {
				return e
			}
			fields.Set("licenseText", jsvalue.String(TransformLicenseText(s, input.CSV)))
		}
		if input.Custom && input.includes("copyright") {
			s, e := read()
			if e != nil {
				return e
			}
			if copyright, ok := ExtractCopyright(s); ok {
				fields.Set("copyright", jsvalue.String(copyright))
			}
		}
	}
	return nil
}
