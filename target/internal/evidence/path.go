package evidence

import "path/filepath"

func EvidencePath(root, path string, relative bool) string {
	if !relative {
		return path
	}
	p, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	if p == "." {
		return ""
	}
	return p
}
