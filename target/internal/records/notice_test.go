package records

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"theseus/license-checker/internal/npmgraph"
)

func TestApplyNotices(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"NOTICE", "NOTICE.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	n := &npmgraph.Node{Path: dir}
	r := Record{}
	if err := ApplyNotices(&r, n, []string{"NOTICE", "NOTICE.txt"}, dir, OSEvidenceFS{}); err != nil || r.Fields[0].Value != "NOTICE.txt" {
		t.Fatal(r, err)
	}
	if err := os.Remove(filepath.Join(dir, "NOTICE.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "NOTICE"), filepath.Join(dir, "NOTICE.txt")); err != nil {
		t.Fatal(err)
	}
	r = Record{}
	if err := ApplyNotices(&r, n, []string{"NOTICE", "NOTICE.txt"}, dir, OSEvidenceFS{}); err != nil || r.Fields[0].Value != "NOTICE" {
		t.Fatal(r, err)
	}
	if err := ApplyNotices(&r, n, []string{"NOTICE"}, dir, failStatFS{}); !errors.Is(err, syscall.EACCES) {
		t.Fatal(err)
	}
}

func TestIsNoticeName(t *testing.T) {
	for _, tt := range []struct {
		name string
		want bool
	}{{"NOTICE.txt", true}, {"NOTICE.txt.txt", false}, {"license", false}} {
		if got := IsNoticeName(tt.name); got != tt.want {
			t.Errorf("%q: %v", tt.name, got)
		}
	}
}

func TestNoticeFile(t *testing.T) {
	dir := t.TempDir()
	if got := NoticeFile(dir); got != "" {
		t.Fatal(got)
	}
	p := filepath.Join(dir, "NOTICE.txt")
	if err := os.WriteFile(p, []byte("Alpha notices\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if got := NoticeFile(dir); got != p {
		t.Fatalf("%q != %q", got, p)
	}
}
