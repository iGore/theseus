package npmgraph

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

type Hosted struct {
	Type, User, Project, Auth, Committish, Representation string
}

var hostedShort = regexp.MustCompile(`^[^:@%/\s.\-][^:@%/\s]*/[^:@\s/%]+(?:#.*)?$`)
var hostedSCP = regexp.MustCompile(`^([^@]+)@([^:/]+):/?((?:[^/]+/)?[^/]+?)(?:\.git)?(#.*)?$`)
var hostedGist = regexp.MustCompile(`^[a-z0-9]{32,}$`)

func parseHosted(s string) *Hosted {
	if s == "" {
		return nil
	}
	if hostedShort.MatchString(s) {
		s = "github:" + s
	}
	for _, typ := range []string{"github", "bitbucket", "gitlab", "gist"} {
		prefix := typ + ":"
		if strings.HasPrefix(s, prefix) {
			rest := strings.TrimPrefix(s, prefix)
			body, fragment, _ := strings.Cut(rest, "#")
			if at := strings.Index(body, "@"); at >= 0 {
				body = body[at+1:]
			}
			parts := strings.SplitN(body, "/", 2)
			user, project := "", parts[0]
			if len(parts) == 2 {
				user, project = parts[0], parts[1]
			}
			user, err1 := url.PathUnescape(user)
			project, err2 := url.PathUnescape(strings.TrimSuffix(project, ".git"))
			fragment, err3 := url.PathUnescape(fragment)
			if err1 != nil || err2 != nil || err3 != nil || project == "" {
				return nil
			}
			return &Hosted{Type: typ, User: user, Project: project, Committish: fragment, Representation: "shortcut"}
		}
	}
	if m := hostedSCP.FindStringSubmatch(s); m != nil {
		s = "git+ssh://" + m[1] + "@" + m[2] + "/" + m[3] + m[4]
	}
	u, err := url.Parse(s)
	if err != nil {
		return nil
	}
	host := strings.TrimPrefix(strings.ToLower(u.Host), "www.")
	typ := ""
	switch host {
	case "github.com":
		typ = "github"
	case "bitbucket.org":
		typ = "bitbucket"
	case "gitlab.com":
		typ = "gitlab"
	case "gist.github.com":
		typ = "gist"
	default:
		return nil
	}
	scheme := u.Scheme
	if scheme != "git+ssh" && scheme != "git+https" && scheme != "ssh" && scheme != "https" && !(typ == "github" && (scheme == "git" || scheme == "http")) && !(typ == "gist" && scheme == "git") {
		return nil
	}
	p := strings.TrimPrefix(u.EscapedPath(), "/")
	p = strings.TrimSuffix(strings.TrimSuffix(p, "/"), ".git")
	parts := strings.SplitN(p, "/", 2)
	user, project := "", ""
	if len(parts) == 2 {
		user, project = parts[0], parts[1]
	} else if typ == "gist" {
		project = parts[0]
	} else {
		return nil
	}
	if user == "" && typ != "gist" || project == "" || typ != "gitlab" && strings.Contains(project, "/") || typ == "gitlab" && (strings.Contains(project, "/-/") || strings.Contains(project, "/repository/")) || typ == "gist" && !hostedGist.MatchString(project) {
		return nil
	}
	user, err = url.PathUnescape(user)
	if err != nil {
		return nil
	}
	project, err = url.PathUnescape(project)
	if err != nil {
		return nil
	}
	repr := scheme
	if scheme == "git+ssh" || scheme == "ssh" {
		repr = "sshurl"
	}
	if scheme == "git+https" {
		repr = "https"
	}
	auth := ""
	if u.User != nil && (scheme == "https" || scheme == "http" || scheme == "git+https" || scheme == "git") {
		auth = u.User.String()
	}
	return &Hosted{Type: typ, User: user, Project: project, Auth: auth, Committish: u.Fragment, Representation: repr}
}

func hostedEncode(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune("-_.!~*'()", rune(c)) {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

func (h *Hosted) domain() string {
	switch h.Type {
	case "github":
		return "github.com"
	case "gitlab":
		return "gitlab.com"
	case "bitbucket":
		return "bitbucket.org"
	default:
		return "gist.github.com"
	}
}

func (h *Hosted) projectPath() string {
	parts := strings.Split(h.Project, "/")
	for i := range parts {
		parts[i] = hostedEncode(parts[i])
	}
	if h.Type == "gist" {
		return strings.Join(parts, "/")
	}
	return hostedEncode(h.User) + "/" + strings.Join(parts, "/")
}

func (h *Hosted) hash() string {
	if h.Committish != "" {
		return "#" + h.Committish
	}
	return ""
}

func (h *Hosted) representation(rep string) string {
	path, domain, hash := h.projectPath(), h.domain(), h.hash()
	auth := ""
	if h.Auth != "" && h.Type != "gist" {
		auth = h.Auth + "@"
	}
	switch rep {
	case "shortcut":
		return h.Type + ":" + path + hash
	case "https":
		return "git+https://" + auth + domain + "/" + path + ".git" + hash
	case "http":
		return "http://" + auth + domain + "/" + path + ".git" + hash
	case "git":
		if h.Type == "github" || h.Type == "gist" {
			return "git://" + auth + domain + "/" + path + ".git" + hash
		}
	}
	return "git+ssh://git@" + domain + "/" + path + ".git" + hash
}

func hostedRepository(s string) string {
	h := parseHosted(s)
	if h == nil {
		return s
	}
	if h.Representation == "shortcut" {
		return h.representation("https")
	}
	return h.representation(h.Representation)
}

func hostedRange(s string) string {
	h := parseHosted(s)
	if h == nil {
		return s
	}
	return h.representation(h.Representation)
}

func hostedBugs(s string) string {
	h := parseHosted(s)
	if h == nil || h.Type == "bitbucket" {
		return ""
	}
	if h.Type == "gist" {
		return "https://" + h.domain() + "/" + h.projectPath()
	}
	return "https://" + h.domain() + "/" + h.projectPath() + "/issues"
}

func hostedDocs(s string) string {
	h := parseHosted(s)
	if h == nil {
		return ""
	}
	base := "https://" + h.domain() + "/" + h.projectPath()
	if h.Type == "gist" {
		if h.Committish != "" {
			base += "/" + hostedEncode(h.Committish)
		}
		return base
	}
	if h.Committish != "" {
		tree := "tree"
		if h.Type == "bitbucket" {
			tree = "src"
		}
		base += "/" + tree + "/" + hostedEncode(h.Committish)
	}
	return base + "#readme"
}
