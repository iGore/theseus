package derive

import (
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"theseus.local/licensechecker/model"
)

var candidatePatterns = []*regexp.Regexp{regexp.MustCompile(`^LICENSE$`), regexp.MustCompile(`^LICENSE-\w+$`), regexp.MustCompile(`^LICENCE$`), regexp.MustCompile(`^LICENCE-\w+$`), regexp.MustCompile(`^COPYING$`), regexp.MustCompile(`^README$`)}

// extname follows Node POSIX rules, notably dotfiles and '..'.
func extname(s string) string {
	base := path.Base(s)
	i := strings.LastIndexByte(base, '.')
	if i <= 0 || base == ".." {
		return ""
	}
	return base[i:]
}
func stem(s string) string {
	// All full-uppercase multi-rune expansions consisting only of ASCII
	// letters; other expansions cannot match the ASCII-only candidate groups.
	s = strings.NewReplacer("ß", "SS", "ﬀ", "FF", "ﬁ", "FI", "ﬂ", "FL", "ﬃ", "FFI", "ﬄ", "FFL", "ﬅ", "ST", "ﬆ", "ST").Replace(strings.TrimSuffix(path.Base(s), extname(s)))
	return strings.ToUpper(s)
}

// LicenseFiles chooses the first entry per group without sorting or type checks.
func LicenseFiles(names []string) []string {
	var out []string
	for _, re := range candidatePatterns {
		for _, name := range names {
			if re.MatchString(stem(name)) {
				out = append(out, name)
				break
			}
		}
	}
	return out
}
func join(a, b string) string { return path.Join(a, b) }
func nodePath(n model.PropertyView) (string, error) {
	v := n.OrdinaryGet("path")
	if v.Kind() == model.UndefinedKind {
		return "", nil
	}
	if v.Kind() != model.StringKind {
		return "", &model.Fault{Kind: "Type", Stage: "derive", Operation: "path.join", Message: "path must be a string"}
	}
	return v.String(), nil
}
func filePath(base model.Value, p string) (model.Value, error) {
	if !model.Truthy(base) {
		return model.String(p), nil
	}
	if base.Kind() != model.StringKind {
		return model.Undefined(), &model.Fault{Kind: "Type", Stage: "derive", Operation: "path.relative", Message: "base path must be a string"}
	}
	s, err := filepath.Rel(base.String(), p)
	if err != nil {
		return model.Undefined(), fault("path.relative", p, err)
	}
	if s == "." {
		s = ""
	}
	return model.String(s), nil
}
