package installed

import (
	"path/filepath"
	"sort"
	"strings"
	"theseus/license-checker/internal/diag"
	"theseus/license-checker/internal/localfs"
)

func ExpandScope(scope string, children []string) []string {
	out := []string{}
	for _, c := range children {
		if c != "" && c != "." && c != ".." {
			out = append(out, scope+"/"+c)
		}
	}
	sort.Strings(out)
	return out
}
func ReadScoped(dir string, loggers ...*diag.Loggers) ([]string, error) {
	return readScopedFS(dir, localfs.OS{}, loggers...)
}

func readScopedFS(dir string, fs interface {
	ReadDir(string) ([]string, error)
}, loggers ...*diag.Loggers) ([]string, error) {
	log := func(f string, a ...any) {
		if len(loggers) > 0 && loggers[0] != nil {
			loggers[0].RDS(f, a...)
		}
	}
	kids, e := fs.ReadDir(dir)
	if e != nil {
		return nil, e
	}
	sort.Strings(kids)
	log("dir=%j, kids=%j", dir, kids)
	scopes := []string{}
	out := []string{}
	for _, k := range kids {
		if strings.HasPrefix(k, "@") {
			scopes = append(scopes, k)
		} else {
			out = append(out, k)
		}
	}
	log("scopes=%j", scopes)
	for _, scope := range scopes {
		p, _ := filepath.Abs(filepath.Join(dir, scope))
		log("root=%j scope=%j scopedir=%j", dir, scope, p)
		sub, e := fs.ReadDir(p)
		if e != nil {
			return nil, e
		}
		sort.Strings(sub)
		filtered := []string{}
		for _, s := range sub {
			if s != "" && s != "." && s != ".." {
				filtered = append(filtered, s)
				out = append(out, scope+"/"+s)
			}
		}
		log("scope=%j scopekids=%j kids=%j", scope, filtered, out)
	}
	sort.Strings(out)
	return out, nil
}
