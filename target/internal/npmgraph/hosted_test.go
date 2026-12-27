package npmgraph

import "testing"

func TestParseHosted(t *testing.T) {
	h := parseHosted("github:team/tool")
	if h == nil || h.Type != "github" || h.User != "team" || h.Project != "tool" {
		t.Fatalf("unexpected host: %+v", h)
	}
	if parseHosted("https://ignored.example/old.git") != nil {
		t.Fatal("unknown host accepted")
	}
	for _, s := range []string{"team/tool", "git@github.com:team/tool.git", "https://github.com/team/tool.git"} {
		if h := parseHosted(s); h == nil || h.User != "team" || h.Project != "tool" {
			t.Errorf("%s: %+v", s, h)
		}
	}
}

func TestHostedRepository(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"github:team/tool", "git+https://github.com/team/tool.git"},
		{"https://ignored.example/old.git", "https://ignored.example/old.git"},
		{"https://github.com/team/tool", "git+https://github.com/team/tool.git"},
	} {
		if got := hostedRepository(tc.input); got != tc.want {
			t.Errorf("%s: %s", tc.input, got)
		}
	}
}

func TestHostedRange(t *testing.T) {
	if got := hostedRange("github:team/tool"); got != "github:team/tool" {
		t.Fatal(got)
	}
}

func TestHostedBugs(t *testing.T) {
	if got := hostedBugs("github:team/tool"); got != "https://github.com/team/tool/issues" {
		t.Fatal(got)
	}
}

func TestHostedDocs(t *testing.T) {
	if got := hostedDocs("github:team/tool"); got != "https://github.com/team/tool#readme" {
		t.Fatal(got)
	}
}
