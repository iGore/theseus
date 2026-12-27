package npmgraph

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func expandScopedNames(base string, entries []string) ([]string, error) {
	names := []string{}
	for _, name := range entries {
		if !strings.HasPrefix(name, "@") {
			names = append(names, name)
			continue
		}
		children, err := os.ReadDir(filepath.Join(base, name))
		if err != nil {
			return []string{}, err
		}
		for _, child := range children {
			n := child.Name()
			if n != "" && n != "." && n != ".." {
				names = append(names, name+"/"+n)
			}
		}
	}
	sort.Strings(names)
	return names, nil
}

func InstalledNames(dir string) ([]string, error) {
	base := filepath.Join(dir, "node_modules")
	entries, err := os.ReadDir(base)
	if err != nil {
		return []string{}, nil
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	names, err = expandScopedNames(base, names)
	if err != nil {
		return []string{}, nil
	}
	return names, nil
}
