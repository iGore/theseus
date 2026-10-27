package installed

import (
	"context"
	"errors"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"theseus.local/licensechecker/internal/nodepath"
	"theseus.local/licensechecker/model"
)

// The selected source deliberately uses an unescaped dot before "bin".
var scriptPrefix = regexp.MustCompile(`^(\.[/\\])?node_modules[/\\][^\r\n\x{2028}\x{2029}]bin[/\\]`)
var markdown = regexp.MustCompile(`(?i)\.m?a?r?k?d?o?w?n?$`)

// glob covers every pattern used by read-json extras. Globstar never descends
// through symlink directories; a trailing ordinary component may follow links.
func (n *Normalizer) glob(ctx context.Context, dir, pattern string) ([]string, error) {
	out := []string{}
	var walk func(string, string, bool) error
	walk = func(d, prefix string, recursive bool) error {
		if e := ctx.Err(); e != nil {
			return e
		}
		names, e := n.fs.ReadDirNames(ctx, d)
		if e != nil {
			if errors.Is(e, fs.ErrNotExist) || errors.Is(e, syscall.ENOTDIR) || errors.Is(e, syscall.ELOOP) || errors.Is(e, syscall.ENAMETOOLONG) {
				return nil
			}
			return e
		}
		for _, name := range names {
			if strings.HasPrefix(name, ".") {
				continue
			}
			p := path.Join(d, name)
			st, e := n.fs.Lstat(ctx, p)
			if e != nil {
				continue
			}
			rel := path.Join(prefix, name)
			isdir := st.IsDir()
			if !isdir && st.Mode()&fs.ModeSymlink != 0 {
				if target, er := n.fs.Stat(ctx, p); er == nil {
					isdir = target.IsDir()
				}
			}
			match := false
			switch pattern {
			case "*.gyp":
				match = strings.HasSuffix(name, ".gyp")
			case "server.js":
				match = name == "server.js"
			case "{README,README.*}":
				up := strings.ToUpper(name)
				match = up == "README" || strings.HasPrefix(up, "README.")
			case "**":
				match = true
			case "**/*.[0-9]":
				ext := path.Ext(name)
				match = len(ext) == 2 && ext[1] >= '0' && ext[1] <= '9'
			}
			if match {
				if pattern == "{README,README.*}" && isdir {
					rel += "/"
				}
				out = append(out, rel)
			}
			if recursive && st.IsDir() {
				if e := walk(p, path.Join(prefix, name), true); e != nil {
					return e
				}
			}
			if recursive && pattern == "**/*.[0-9]" && st.Mode()&fs.ModeSymlink != 0 && isdir {
				if e := walk(p, path.Join(prefix, name), false); e != nil {
					return e
				}
			}
		}
		return nil
	}
	e := walk(dir, "", strings.HasPrefix(pattern, "**"))
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if pattern == "{README,README.*}" {
			a, b = strings.ToLower(a), strings.ToLower(b)
		}
		return model.JSCompare(a, b) < 0
	})
	return out, e
}
func (n *Normalizer) extras(ctx context.Context, dir string, o model.PropertyView) error {
	s := scriptValue(o)
	if !model.Truthy(property(s, "install")) && !model.Truthy(property(s, "preinstall")) {
		g, e := n.glob(ctx, dir, "*.gyp")
		if e != nil {
			return e
		}
		if len(g) > 0 {
			if err := setScript(o, "install", model.String("node-gyp rebuild")); err != nil {
				return err
			}
			o.Set("gypfile", model.Bool(true))
		}
	}
	s = scriptValue(o)
	if !model.Truthy(property(s, "start")) {
		g, e := n.glob(ctx, dir, "server.js")
		if e != nil {
			return e
		}
		if len(g) > 0 {
			if err := setScript(o, "start", model.String("node server.js")); err != nil {
				return err
			}
		}
	}
	if s = o.Get("scripts"); model.Truthy(s) {
		keys, err := model.OwnKeys(s)
		if err != nil {
			return err
		}
		for _, k := range keys {
			v := property(s, k)
			if v.Kind() != model.StringKind {
				deleteProperty(s, k)
			} else {
				if err := setProperty(s, k, textValue(scriptPrefix.ReplaceAllString(rawText(v), ""))); err != nil {
					return err
				}
			}
		}
	}
	if !truth(o, "contributors") {
		if b, e := n.fs.ReadFile(ctx, path.Join(dir, "AUTHORS")); e == nil {
			a := model.NewArray()
			for _, line := range strings.Split(text(b), "\n") {
				line = jsTrim(line)
				if line != "" && !strings.HasPrefix(line, "#") {
					a.Elements = append(a.Elements, model.String(line))
				}
			}
			o.Set("contributors", model.ArrayValue(a))
		}
	}
	if !truth(o, "readme") {
		files, e := n.glob(ctx, dir, "{README,README.*}")
		if e != nil {
			return e
		}
		clean := []string{}
		for _, f := range files {
			if !strings.HasSuffix(f, "/") {
				clean = append(clean, f)
			}
		}
		if len(clean) > 0 {
			chosen := clean[0]
			for _, f := range clean {
				if markdown.MatchString(f) {
					chosen = f
					break
				}
				if strings.HasSuffix(f, "README") {
					chosen = f
				}
			}
			if b, e := n.fs.ReadFile(ctx, path.Join(dir, chosen)); e == nil {
				o.Set("readme", model.String(text(b)))
				o.Set("readmeFilename", model.String(chosen))
			}
		}
	}
	dirs := obj(o, "directories")
	if dirs != nil && !truth(o, "man") && truth(dirs, "man") {
		if dirs.Get("man").Kind() != model.StringKind {
			return &model.Fault{Kind: "Type", Stage: "manifest", Operation: "directories.man path"}
		}
		d := n.resolve(dir, dirs.Get("man").String())
		files, e := n.glob(ctx, d, "**/*.[0-9]")
		if e != nil {
			return e
		}
		a := model.NewArray()
		for _, f := range files {
			a.Elements = append(a.Elements, model.String(path.Join(d, f)))
		}
		o.Set("man", model.ArrayValue(a))
	}
	var bins []string
	if a := o.Get("bin").Array(); a != nil {
		bins = []string{}
		for i := range a.Elements {
			v, present := a.LookupIndex(i)
			if !present {
				continue
			}
			if !model.Truthy(v) {
				continue
			}
			if v.Kind() != model.StringKind {
				return &model.Fault{Kind: "Type", Stage: "manifest", Operation: "bin.charAt"}
			}
			bins = append(bins, stringOf(v))
		}
	} else if !truth(o, "bin") && dirs != nil && truth(dirs, "bin") {
		if dirs.Get("bin").Kind() != model.StringKind {
			return &model.Fault{Kind: "Type", Stage: "manifest", Operation: "directories.bin path"}
		}
		var e error
		bins, e = n.glob(ctx, n.resolve(dir, dirs.Get("bin").String()), "**")
		if e != nil {
			return e
		}
	}
	if bins != nil {
		base := "."
		if dirs != nil && truth(dirs, "bin") {
			if dirs.Get("bin").Kind() != model.StringKind {
				return &model.Fault{Kind: "Type", Stage: "manifest", Operation: "bin join"}
			}
			base = stringOf(dirs.Get("bin"))
		}
		b := model.NewObject()
		for _, f := range bins {
			if f != "" && !strings.HasPrefix(f, ".") {
				b.OrdinarySet(path.Base(f), model.String(path.Join(base, f)))
			}
		}
		o.Set("bin", model.ObjectValue(b))
	}
	if !truth(o, "gitHead") {
		if b, e := n.fs.ReadFile(ctx, path.Join(dir, ".git/HEAD")); e == nil {
			h := text(b)
			if strings.HasPrefix(h, "ref: ") {
				b, e = n.fs.ReadFile(ctx, n.resolve(dir, ".git", jsTrim(strings.TrimPrefix(h, "ref: "))))
				if e == nil && len(b) > 0 {
					o.Set("gitHead", model.String(jsTrim(strings.TrimPrefix(text(b), "ref: "))))
				}
			} else {
				o.Set("gitHead", model.String(jsTrim(h)))
			}
		}
	}
	return ctx.Err()
}

func (n *Normalizer) resolve(dir string, parts ...string) string {
	if a, ok := n.fs.(interface{ Absolute(string) string }); ok {
		dir = a.Absolute(dir)
	}
	return nodepath.Resolve(dir, parts...)
}
