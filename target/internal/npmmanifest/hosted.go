package npmmanifest

import (
	"net/url"
	"regexp"
	"strings"
)

type Hosted struct{ Type, User, Project, Committish, Auth, Representation string }

var shorthand = regexp.MustCompile(`^[^:@%/\s.\-][^:@%/\s]*/[^:@\s/%]+(?:#.*)?$`)
var scp = regexp.MustCompile(`^([^@]+)@([^:/]+):/?([^#]+)(?:#(.*))?$`)
var gistID = regexp.MustCompile(`^[a-z0-9]{32,}$`)

func ParseHosted(raw string) (Hosted, bool) {
	var h Hosted
	if shorthand.MatchString(raw) {
		raw = "github:" + raw
	}
	if m := scp.FindStringSubmatch(raw); m != nil {
		raw = "git+ssh://" + m[1] + "@" + m[2] + "/" + m[3] + "#" + m[4]
	}
	u, e := url.Parse(raw)
	if e != nil {
		return h, false
	}
	domains := map[string]string{"github.com": "github", "gitlab.com": "gitlab", "bitbucket.org": "bitbucket", "gist.github.com": "gist"}
	kind := u.Scheme
	shortcut := map[string]bool{"github": true, "gitlab": true, "bitbucket": true, "gist": true}[kind]
	if shortcut {
		h.Type = kind
		h.Representation = "shortcut"
		h.Project = strings.TrimPrefix(u.Opaque, "/")
		if h.Project == "" {
			h.Project = strings.TrimPrefix(u.Path, "/")
		}
	} else {
		h.Type = domains[strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")]
		if h.Type == "" {
			return Hosted{}, false
		}
		switch u.Scheme {
		case "git", "http", "https", "ssh", "git+ssh", "git+https":
		default:
			return Hosted{}, false
		}
		if h.Type != "github" && h.Type != "gist" && (u.Scheme == "git" || u.Scheme == "http") {
			return Hosted{}, false
		}
		h.Project = strings.Trim(u.Path, "/")
		h.Representation = u.Scheme
		if u.User != nil && (u.Scheme == "https" || u.Scheme == "git+https" || u.Scheme == "http" || u.Scheme == "git") {
			h.Auth = u.User.String()
		}
	}
	h.Committish = u.Fragment
	h.Project = strings.TrimSuffix(h.Project, ".git")
	parts := strings.SplitN(h.Project, "/", 2)
	if len(parts) == 2 {
		h.User, h.Project = parts[0], parts[1]
	} else if h.Type != "gist" {
		return Hosted{}, false
	}
	if h.User == "" && h.Type != "gist" || h.Project == "" {
		return Hosted{}, false
	}
	if h.Type != "gitlab" && strings.Contains(h.Project, "/") {
		return Hosted{}, false
	}
	if h.Type == "gist" && !shortcut && !gistID.MatchString(h.Project) {
		return Hosted{}, false
	}
	if h.Type == "gitlab" && !shortcut && (strings.Contains(h.Project, "/-/") || strings.Contains(h.Project, "/repository/archive.tar.gz?") || strings.Contains(h.Project, "/repository/") && strings.HasSuffix(h.Project, "/archive.tar.gz")) {
		return Hosted{}, false
	}
	return h, true
}

type URLs struct{ Repository, Bugs, Homepage, Shortcut, Tarball string }

func HostedURLs(h Hosted) URLs {
	domains := map[string]string{"github": "github.com", "gitlab": "gitlab.com", "bitbucket": "bitbucket.org", "gist": "gist.github.com"}
	domain := domains[h.Type]
	project := h.User + "/" + h.Project
	if h.Type == "gist" {
		project = h.Project
	}
	base := "https://" + domain + "/" + project
	hash := ""
	if h.Committish != "" {
		hash = "#" + h.Committish
	}
	auth := ""
	if h.Auth != "" {
		auth = h.Auth + "@"
	}
	r := URLs{Repository: "git+https://" + auth + domain + "/" + project + ".git" + hash, Bugs: base + "/issues", Homepage: base + "#readme", Shortcut: h.Type + ":" + project + hash}
	if h.Type == "gist" {
		r.Bugs = base
		r.Homepage = base
	}
	branch := h.Committish
	if branch == "" {
		branch = "master"
	}
	switch h.Type {
	case "github":
		r.Tarball = "https://codeload.github.com/" + project + "/tar.gz/" + branch
	case "gitlab":
		r.Tarball = base + "/repository/archive.tar.gz?ref=" + branch
	case "bitbucket":
		r.Tarball = base + "/get/" + branch + ".tar.gz"
	case "gist":
		r.Tarball = "https://codeload.github.com/gist/" + project + "/tar.gz/" + branch
	}
	return r
}
