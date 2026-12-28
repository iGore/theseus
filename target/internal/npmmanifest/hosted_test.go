package npmmanifest

import "testing"

func TestParseHosted(t *testing.T) {
	h, ok := ParseHosted("org/desk")
	if !ok || h.Type != "github" || h.User != "org" || h.Project != "desk" {
		t.Fatal(h, ok)
	}
	if _, ok = ParseHosted("https://example.org/repo.git"); ok {
		t.Fatal("unknown host")
	}
}
func TestHostedURLs(t *testing.T) {
	h, _ := ParseHosted("org/desk")
	if got := HostedURLs(h).Repository; got != "git+https://github.com/org/desk.git" {
		t.Fatal(got)
	}
}
func TestParseHostedRejectInvalidGist(t *testing.T) {
	if _, ok := ParseHosted("https://gist.github.com/user/short"); ok {
		t.Fatal("invalid gist id")
	}
	if _, ok := ParseHosted("gist:short"); !ok {
		t.Fatal("gist shortcut need not have a 32-character ID")
	}
}
