package npmgraph

import "strings"

// NormalizeRepository projects the repository URL into the record form.
func NormalizeRepository(value any) string {
	var s string
	switch v := value.(type) {
	case string:
		s = v
	case map[string]any:
		s, _ = v["url"].(string)
	}
	s = strings.Replace(s, "git+ssh://git@", "git://", 1)
	s = strings.Replace(s, "git+https://github.com", "https://github.com", 1)
	s = strings.Replace(s, "git://github.com", "https://github.com", 1)
	s = strings.Replace(s, "git@github.com:", "https://github.com/", 1)
	return strings.TrimSuffix(s, ".git")
}
