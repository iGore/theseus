// Package nodepath implements the selected POSIX Node path operations.
package nodepath

import (
	"path"
	"path/filepath"
	"strings"
)

func Basename(p string) string {
	if p == "" || strings.Trim(p, "/") == "" {
		return ""
	}
	return path.Base(p)
}
func Dirname(p string) string {
	if p == "" {
		return "."
	}
	// dirname removes the last component lexically, unlike path.Dir which
	// also cleans repeated separators and intermediate dot components.
	root, matchedSlash := p[0] == '/', true
	end := -1
	for i := len(p) - 1; i >= 1; i-- {
		if p[i] == '/' {
			if !matchedSlash {
				end = i
				break
			}
		} else {
			matchedSlash = false
		}
	}
	if end < 0 {
		if root {
			return "/"
		}
		return "."
	}
	if root && end == 1 {
		return "//"
	}
	return p[:end]
}
func Extname(p string) string {
	b := Basename(p)
	if b == ".." {
		return ""
	}
	x := path.Ext(b)
	if x == b {
		return ""
	}
	return x
}
func Join(parts ...string) string {
	r := path.Join(parts...)
	if r == "" {
		return "."
	}
	// Node normalize/join retains the last nonempty segment's trailing slash;
	// Go path.Join drops it. Resolve deliberately does not retain it.
	for i := len(parts) - 1; i >= 0; i-- {
		if parts[i] == "" {
			continue
		}
		if strings.HasSuffix(parts[i], "/") && r != "/" {
			r += "/"
		}
		break
	}
	return r
}

// Resolve walks right to left: a later absolute component discards earlier ones.
func Resolve(cwd string, parts ...string) string {
	r := ""
	for i := len(parts) - 1; i >= 0; i-- {
		if parts[i] == "" {
			continue
		}
		r = parts[i] + "/" + r
		if path.IsAbs(parts[i]) {
			return path.Clean(r)
		}
	}
	return path.Clean(cwd + "/" + r)
}
func Relative(cwd, from, to string) string {
	r, e := filepath.Rel(Resolve(cwd, from), Resolve(cwd, to))
	if e != nil {
		return Resolve(cwd, to)
	}
	if r == "." {
		return ""
	}
	return r
}
