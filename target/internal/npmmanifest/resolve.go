package npmmanifest

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

//go:embed core-data.json
var coreData []byte

var coreSpecs = func() map[string]any {
	var data map[string]any
	if err := json.Unmarshal(coreData, &data); err != nil {
		panic(err)
	}
	return data
}()

// Node 20 is the selected compatibility baseline for the native target.
const coreNodeVersion = "20.0.0"

func isCoreAt(name, version string) bool {
	value, ok := coreSpecs[name]
	if !ok {
		return false
	}
	var matchRange func(string) bool
	matchRange = func(r string) bool {
		for _, spec := range strings.Split(r, "&&") {
			parts := strings.Fields(spec)
			if len(parts) != 2 {
				return false
			}
			a, b := strings.Split(version, "."), strings.Split(parts[1], ".")
			cmp := 0
			for i := 0; i < 3; i++ {
				x, y := 0, 0
				if i < len(a) {
					x, _ = strconv.Atoi(a[i])
				}
				if i < len(b) {
					y, _ = strconv.Atoi(b[i])
				}
				if x < y {
					cmp = -1
					break
				}
				if x > y {
					cmp = 1
					break
				}
			}
			if parts[0] == ">=" && cmp < 0 || parts[0] == "<" && cmp >= 0 {
				return false
			}
		}
		return true
	}
	switch v := value.(type) {
	case bool:
		return v
	case string:
		return matchRange(v)
	case []any:
		for _, item := range v {
			if s, ok := item.(string); ok && matchRange(s) {
				return true
			}
		}
	}
	return false
}

func ResolveLocal(name, basedir string) (string, error) {
	base, e := filepath.Abs(basedir)
	if e != nil {
		return "", e
	}
	var file func(string) string
	file = func(p string) string {
		for _, q := range []string{p, p + ".js"} {
			if st, e := os.Stat(q); e == nil && (st.Mode().IsRegular() || st.Mode()&os.ModeNamedPipe != 0) {
				return q
			}
		}
		return ""
	}
	var dir func(string, int) string
	dir = func(p string, depth int) string {
		if depth > 64 {
			return ""
		}
		if b, e := os.ReadFile(filepath.Join(p, "package.json")); e == nil {
			var pkg struct {
				Main any `json:"main"`
			}
			if json.Unmarshal(b, &pkg) == nil && pkg.Main != nil {
				if m, ok := pkg.Main.(string); ok && m != "" {
					if m == "." || m == "./" {
						m = "index"
					}
					target := filepath.Join(p, m)
					if q := file(target); q != "" {
						return q
					}
					if q := dir(target, depth+1); q != "" {
						return q
					}
				}
			}
		}
		return file(filepath.Join(p, "index"))
	}
	resolve := func(p string) string {
		if q := file(p); q != "" {
			return q
		}
		return dir(p, 0)
	}
	if filepath.IsAbs(name) || name == "." || name == ".." || strings.HasPrefix(name, "./") || strings.HasPrefix(name, "../") {
		p := name
		if !filepath.IsAbs(p) {
			p = filepath.Join(base, p)
		}
		if q := resolve(p); q != "" {
			return q, nil
		}
	} else {
		if isCoreAt(name, coreNodeVersion) {
			return name, nil
		}
		for p := base; ; p = filepath.Dir(p) {
			if q := resolve(filepath.Join(p, "node_modules", name)); q != "" {
				return q, nil
			}
			if filepath.Dir(p) == p {
				break
			}
		}
		if home, e := os.UserHomeDir(); e == nil {
			for _, p := range []string{".node_modules", ".node_libraries"} {
				if q := resolve(filepath.Join(home, p, name)); q != "" {
					return q, nil
				}
			}
		}
	}
	return "", fmt.Errorf("Cannot find module '%s' from '%s'", name, base)
}
