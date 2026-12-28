package npmmanifest

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"theseus/license-checker/internal/jsvalue"
)

var markdown = regexp.MustCompile(`(?i)\.m?a?r?k?d?o?w?n?$`)

func SelectREADME(files []string) string {
	if len(files) == 0 {
		return ""
	}
	fallback := 0
	for i, f := range files {
		if markdown.MatchString(f) {
			return f
		}
		if strings.HasSuffix(f, "README") {
			fallback = i
		}
	}
	return files[fallback]
}

// ReadExtras applies the reached read-package-json extras to a package directory.
func ReadExtras(dir string, o *jsvalue.Object) error {
	get := func(key string) jsvalue.Value { v, _ := o.Get(key); return v }
	truth := func(key string) bool { return jsvalue.Truthy(get(key)) }
	if bin := get("bin"); bin.Kind == jsvalue.StringKind {
		name := get("name")
		if name.Kind == jsvalue.StringKind && name.Text != "" && bin.Text != "" {
			bins := jsvalue.NewObject()
			bins.Set(filepath.Base(name.Text), jsvalue.String(strings.TrimPrefix(filepath.Clean("/"+bin.Text), "/")))
			o.Set("bin", jsvalue.ObjectValue(bins))
		} else {
			o.Delete("bin")
		}
	}
	if bin := get("bin"); bin.Kind == jsvalue.ArrayKind || bin.Kind == jsvalue.ObjectKind {
		values := jsvalue.NewObject()
		if bin.Kind == jsvalue.ArrayKind {
			for _, v := range bin.Array {
				if v.Kind != jsvalue.StringKind {
					return fmt.Errorf("bin array entry must be a string")
				}
				values.Set(filepath.Base(v.Text), v)
			}
		} else {
			values = bin.Object
		}
		clean := jsvalue.NewObject()
		for _, k := range values.Keys() {
			v, _ := values.Get(k)
			base := strings.TrimPrefix(filepath.Clean("/"+filepath.Base(strings.NewReplacer("\\", "/", ":", "/").Replace(k))), "/")
			if v.Kind != jsvalue.StringKind || base == "" || base == "." {
				continue
			}
			target := strings.ReplaceAll(strings.TrimPrefix(filepath.Clean("/"+v.Text), "/"), "\\", "/")
			if target != "" && target != "." {
				clean.Set(base, jsvalue.String(target))
			}
		}
		if len(clean.Keys()) == 0 {
			o.Delete("bin")
		} else {
			o.Set("bin", jsvalue.ObjectValue(clean))
		}
	}
	if v, ok := o.Get("bundledDependencies"); ok {
		if _, present := o.Get("bundleDependencies"); !present {
			o.Set("bundleDependencies", v)
		}
		o.Delete("bundledDependencies")
	}
	bd := get("bundleDependencies")
	if bd.Kind == jsvalue.BooleanKind {
		if !bd.Boolean {
			o.Delete("bundleDependencies")
		} else {
			var values []jsvalue.Value
			if d := get("dependencies"); d.Kind == jsvalue.ObjectKind {
				for _, k := range d.Object.Keys() {
					values = append(values, jsvalue.String(k))
				}
			}
			o.Set("bundleDependencies", jsvalue.Array(values))
		}
	} else if bd.Kind != jsvalue.UndefinedKind && bd.Kind != jsvalue.ArrayKind {
		o.Delete("bundleDependencies")
	}
	scripts := get("scripts")
	if scripts.Kind == jsvalue.ObjectKind {
		for _, key := range scripts.Object.Keys() {
			v, _ := scripts.Object.Get(key)
			if v.Kind != jsvalue.StringKind {
				scripts.Object.Delete(key)
			} else {
				p := regexp.MustCompile(`^(\.[/\\])?node_modules[/\\].bin[/\\]`)
				scripts.Object.Set(key, jsvalue.String(p.ReplaceAllString(v.Text, "")))
			}
		}
	}
	entries, e := os.ReadDir(dir)
	if e != nil && !os.IsNotExist(e) {
		return e
	}
	var readmes []string
	hasgyp := false
	server := false
	for _, ent := range entries {
		n := ent.Name()
		low := strings.ToLower(n)
		if !ent.IsDir() && (low == "readme" || strings.HasPrefix(low, "readme.")) {
			readmes = append(readmes, n)
		}
		if !strings.HasPrefix(n, ".") && strings.HasSuffix(n, ".gyp") {
			hasgyp = true
		}
		if n == "server.js" {
			server = true
		}
	}
	if (hasgyp && !(get("gypfile").Kind == jsvalue.BooleanKind && !get("gypfile").Boolean) || server) && scripts.Kind != jsvalue.ObjectKind {
		scripts = jsvalue.ObjectValue(jsvalue.NewObject())
	}
	if scripts.Kind == jsvalue.ObjectKind {
		if hasgyp && !(get("gypfile").Kind == jsvalue.BooleanKind && !get("gypfile").Boolean) {
			a, _ := scripts.Object.Get("install")
			b, _ := scripts.Object.Get("preinstall")
			if !jsvalue.Truthy(a) && !jsvalue.Truthy(b) {
				scripts.Object.Set("install", jsvalue.String("node-gyp rebuild"))
				o.Set("gypfile", jsvalue.Bool(true))
				o.Set("scripts", scripts)
			}
		}
		if server {
			v, _ := scripts.Object.Get("start")
			if !jsvalue.Truthy(v) {
				scripts.Object.Set("start", jsvalue.String("node server.js"))
				o.Set("scripts", scripts)
			}
		}
	}
	if !truth("contributors") {
		if b, e := os.ReadFile(filepath.Join(dir, "AUTHORS")); e == nil {
			var a []jsvalue.Value
			for _, line := range strings.Split(string(b), "\n") {
				line = strings.TrimSpace(line)
				if line != "" && !strings.HasPrefix(line, "#") {
					a = append(a, jsvalue.String(line))
				}
			}
			o.Set("contributors", jsvalue.Array(a))
		}
	}
	if !truth("readme") && len(readmes) > 0 {
		n := SelectREADME(readmes)
		if b, e := os.ReadFile(filepath.Join(dir, n)); e == nil {
			o.Set("readme", jsvalue.String(string(b)))
			o.Set("readmeFilename", jsvalue.String(n))
		}
	}
	if !truth("gitHead") {
		if b, e := os.ReadFile(filepath.Join(dir, ".git", "HEAD")); e == nil {
			head := strings.TrimSpace(string(b))
			if strings.HasPrefix(head, "ref: ") {
				ref := strings.TrimSpace(strings.TrimPrefix(head, "ref: "))
				if b, e := os.ReadFile(filepath.Join(dir, ".git", ref)); e == nil && len(b) > 0 {
					head = strings.TrimSpace(strings.TrimPrefix(string(b), "ref: "))
				} else {
					head = ""
					if refs, e := os.ReadFile(filepath.Join(dir, ".git", "packed-refs")); e == nil {
						for _, line := range strings.Split(string(refs), "\n") {
							f := strings.Fields(line)
							if len(f) == 2 && len(f[0]) == 40 && f[1] == ref {
								head = f[0]
								break
							}
						}
					}
				}
			}
			if head != "" {
				o.Set("gitHead", jsvalue.String(head))
			}
		}
	}

	directories := get("directories")
	if directories.Kind == jsvalue.ObjectKind {
		man, _ := directories.Object.Get("man")
		if !truth("man") && man.Kind == jsvalue.StringKind && man.Text != "" {
			base := filepath.Join(dir, man.Text)
			var found []jsvalue.Value
			_ = filepath.WalkDir(base, func(p string, d os.DirEntry, e error) error {
				if e != nil {
					return nil
				}
				if p == base {
					return nil
				}
				if strings.HasPrefix(d.Name(), ".") {
					if d.IsDir() {
						return filepath.SkipDir
					}
					return nil
				}
				if len(d.Name()) > 2 && d.Name()[len(d.Name())-2] == '.' && d.Name()[len(d.Name())-1] >= '0' && d.Name()[len(d.Name())-1] <= '9' {
					a, _ := filepath.Abs(p)
					found = append(found, jsvalue.String(a))
				}
				return nil
			})
			o.Set("man", jsvalue.Array(found))
		}
		binDir, _ := directories.Object.Get("bin")
		if !truth("bin") && binDir.Kind == jsvalue.StringKind && binDir.Text != "" {
			base := filepath.Join(dir, binDir.Text)
			bins := jsvalue.NewObject()
			_ = filepath.WalkDir(base, func(p string, d os.DirEntry, e error) error {
				if e != nil {
					return nil
				}
				if p == base {
					return nil
				}
				if strings.HasPrefix(d.Name(), ".") {
					if d.IsDir() {
						return filepath.SkipDir
					}
					return nil
				}
				rel, _ := filepath.Rel(base, p)
				bins.Set(filepath.Base(rel), jsvalue.String(filepath.Join(binDir.Text, rel)))
				return nil
			})
			if len(bins.Keys()) > 0 {
				o.Set("bin", jsvalue.ObjectValue(bins))
			}
		}
	}
	return nil
}
