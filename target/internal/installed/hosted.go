package installed

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"theseus.local/licensechecker/internal/jscompat"
	"unicode/utf8"
)

type hosted struct{ typ, domain, user, project, ref, auth, repr string }

var shorthand = regexp.MustCompile(`^[^:@%/` + jscompat.SpaceRunes + `.-][^:@%/` + jscompat.SpaceRunes + `]*/[^:@` + jscompat.SpaceRunes + `/%]+(?:#[^\r\n\x{2028}\x{2029}]*)?$`)
var scp = regexp.MustCompile(`^[^@]+@([^:]+):/?((?:[^/]+/)?[^/]+?)(?:\.git)?(#.*)?$`)

func host(s string) *hosted {
	h, _ := parseHost(s)
	return h
}

func decodeComponent(s string) (string, error) {
	v, err := url.PathUnescape(s)
	if err != nil || !utf8.ValidString(v) {
		return "", fmt.Errorf("invalid hosted URL component: %q", s)
	}
	return v, nil
}

// parseHost retains decodeURIComponent failures as terminal errors; they are
// different from a well-formed URL which simply names an unsupported host.
func parseHost(s string) (*hosted, error) {
	if shorthand.MatchString(s) {
		s = "github:" + s
	}
	h := &hosted{}
	if i := strings.IndexByte(s, '#'); i >= 0 {
		var err error
		h.ref, err = decodeComponent(s[i+1:])
		if err != nil {
			return nil, err
		}
		s = s[:i]
	}
	for _, x := range []struct{ t, d string }{{"github", "github.com"}, {"bitbucket", "bitbucket.org"}, {"gitlab", "gitlab.com"}, {"gist", "gist.github.com"}} {
		if strings.HasPrefix(s, x.t+":") {
			h.typ = x.t
			h.domain = x.d
			h.repr = "shortcut"
			s = strings.TrimPrefix(s, x.t+":")
			break
		}
	}
	if h.typ == "" {
		// Node's legacy url.parse retains malformed path escapes until the
		// hosted pathmatch/decodeURIComponent step. Go Parse rejects them early.
		// Shield percent signs during structural parsing, then restore the raw
		// escaped spelling exactly once; never decode an unsupported host path.
		u, e := url.Parse(strings.ReplaceAll(s, "%", "%25"))
		isSCP := false
		if m := scp.FindStringSubmatch(s); m != nil {
			u = &url.URL{Scheme: "git+ssh", Host: m[1], Path: "/" + m[2]}
			e = nil
			isSCP = true
		}
		if e != nil {
			return nil, nil
		}
		if !isSCP {
			u.Host = strings.ToLower(u.Host)
		}
		if u.User != nil && (u.Scheme == "git" || u.Scheme == "https" || u.Scheme == "git+https" || u.Scheme == "http" || u.Scheme == "git+http") {
			var err error
			h.auth, err = decodeComponent(strings.ReplaceAll(u.User.String(), "%25", "%"))
			if err != nil {
				return nil, err
			}
		}
		for _, x := range []struct{ t, d string }{{"github", "github.com"}, {"bitbucket", "bitbucket.org"}, {"gitlab", "gitlab.com"}, {"gist", "gist.github.com"}} {
			if u.Host == x.d {
				h.typ = x.t
				h.domain = x.d
			}
		}
		if h.typ == "" {
			return nil, nil
		}
		switch u.Scheme {
		case "git":
			if h.typ != "github" && h.typ != "gist" {
				return nil, nil
			}
			h.repr = "git"
		case "http":
			if h.typ != "github" {
				return nil, nil
			}
			h.repr = "http"
		case "https", "git+https":
			h.repr = "https"
		case "ssh", "git+ssh":
			h.repr = "sshurl"
		default:
			return nil, nil
		}
		if isSCP {
			s = u.Path
		} else {
			s = strings.ReplaceAll(u.EscapedPath(), "%25", "%")
		}
		if u.RawQuery != "" || u.ForceQuery {
			s += "?" + strings.ReplaceAll(u.RawQuery, "%25", "%")
		}
	}
	parts := strings.Split(strings.TrimPrefix(s, "/"), "/")
	if h.repr == "shortcut" && len(parts) >= 2 {
		h.user = parts[0]
		h.project = strings.Join(parts[1:], "/")
	} else if len(parts) == 2 {
		h.user = parts[0]
		h.project = parts[1]
	} else if len(parts) == 1 && h.typ == "gist" {
		h.project = parts[0]
	} else {
		return nil, nil
	}
	h.project = strings.TrimSuffix(h.project, ".git")
	if h.project == "" {
		return nil, nil
	}
	if h.typ == "gist" && h.repr != "shortcut" && !regexp.MustCompile(`^[a-z0-9]+$`).MatchString(h.project) {
		return nil, nil
	}
	for _, p := range []*string{&h.user, &h.project} {
		v, e := decodeComponent(*p)
		if e != nil {
			return nil, e
		}
		*p = v
	}
	return h, nil
}
func (h *hosted) https() string { return h.fill("https", "") }
func (h *hosted) value(repository bool) string {
	switch h.repr {
	case "shortcut":
		if repository {
			return h.https()
		}
		return h.fill("shortcut", "")
	case "git":
		return h.fill("git", "")
	case "sshurl":
		return h.fill("sshurl", "")
	case "http":
		return h.fill("sshurl", "")
	default:
		return h.https()
	}
}
func (h *hosted) docs() string {
	return h.fill("docs", "")
}
func (h *hosted) bugs() string {
	return h.fill("bugs", "")
}
