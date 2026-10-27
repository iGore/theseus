package installed

import (
	"fmt"
	"strings"
)

// Complete hosted-git-info 2.1.4 templates, defaults followed by host overrides.
var hostDefaults = [...][2]string{
	{"ssh", "git@{domain}:{user}/{project}.git{#committish}"},
	{"sshurl", "git+ssh://git@{domain}/{user}/{project}.git{#committish}"},
	{"browse", "https://{domain}/{user}/{project}{/tree/committish}"},
	{"docs", "https://{domain}/{user}/{project}{/tree/committish}#readme"},
	{"https", "git+https://{auth@}{domain}/{user}/{project}.git{#committish}"},
	{"file", "https://{domain}/{user}/{project}/raw/{committish}/{path}"},
	{"shortcut", "{type}:{user}/{project}{#committish}"}, {"path", "{user}/{project}{#committish}"},
}
var hostOverrides = [...][3]string{
	{"github", "file", "https://{auth@}raw.githubusercontent.com/{user}/{project}/{committish}/{path}"},
	{"github", "bugs", "https://{domain}/{user}/{project}/issues"},
	{"github", "git", "git://{auth@}{domain}/{user}/{project}.git{#committish}"},
	{"gitlab", "docs", "https://{domain}/{user}/{project}{/tree/committish}#README"},
	{"gitlab", "bugs", "https://{domain}/{user}/{project}/issues"},
	{"gist", "file", "https://gist.githubusercontent.com/{user}/{project}/raw{/committish}/{path}"},
	{"gist", "bugs", "https://{domain}/{project}"},
	{"gist", "git", "git://{domain}/{project}.git{#committish}"},
	{"gist", "ssh", "git@{domain}:/{project}.git{#committish}"},
	{"gist", "sshurl", "git+ssh://git@{domain}/{project}.git{#committish}"},
	{"gist", "browse", "https://{domain}/{project}{/committish}"},
	{"gist", "docs", "https://{domain}/{project}{/committish}"},
	{"gist", "https", "git+https://{domain}/{project}.git{#committish}"},
	{"gist", "shortcut", "{type}:{project}{#committish}"}, {"gist", "path", "{project}{#committish}"},
}

func component(s string) string {
	var b strings.Builder
	for _, c := range []byte(s) {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune("-_.!~*'()", rune(c)) {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}
func (h *hosted) fill(name, p string) string {
	template := ""
	for _, x := range hostDefaults {
		if x[0] == name {
			template = x[1]
		}
	}
	for _, x := range hostOverrides {
		if x[0] == h.typ && x[1] == name {
			template = x[2]
		}
	}
	tree := "tree"
	if h.typ == "bitbucket" {
		tree = "src"
	}
	auth, hash, treeRef, slashRef := "", "", "", ""
	ref := "master"
	if h.auth != "" {
		auth = h.auth + "@"
	}
	if h.ref != "" {
		ref = component(h.ref)
		hash = "#" + h.ref
		treeRef = "/" + tree + "/" + ref
		slashRef = "/" + ref
	}
	// _fill first encodes ordinary variables, then appends the raw derived
	// auth/hash variables. JS replacement strings interpret $$, $&, $`, $'.
	// Sequential replacement also matters when a raw ref contains a later key.
	for _, kv := range [][2]string{
		{"path", component(strings.TrimLeft(p, "/"))},
		{"type", component(h.typ)}, {"domain", h.domain}, {"treepath", tree},
		{"user", component(h.user)}, {"auth", component(h.auth)}, {"project", component(h.project)}, {"committish", ref},
		{"auth@", auth}, {"#committish", hash}, {"/tree/committish", treeRef}, {"/committish", slashRef},
	} {
		template = replaceTemplate(template, "{"+kv[0]+"}", kv[1])
	}
	return template
}

func replaceTemplate(s, needle, replacement string) string {
	var b strings.Builder
	offset := 0
	for {
		i := strings.Index(s[offset:], needle)
		if i < 0 {
			b.WriteString(s[offset:])
			break
		}
		i += offset
		end := i + len(needle)
		b.WriteString(s[offset:i])
		for j := 0; j < len(replacement); j++ {
			if replacement[j] == '$' && j+1 < len(replacement) {
				switch replacement[j+1] {
				case '$':
					b.WriteByte('$')
					j++
					continue
				case '&':
					b.WriteString(needle)
					j++
					continue
				case '`':
					b.WriteString(s[:i])
					j++
					continue
				case '\'':
					b.WriteString(s[end:])
					j++
					continue
				}
			}
			b.WriteByte(replacement[j])
		}
		offset = end
	}
	return b.String()
}
