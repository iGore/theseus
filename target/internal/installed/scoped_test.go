package installed

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"syscall"
	"testing"
	"theseus/license-checker/internal/diag"
)

func TestExpandScope(t *testing.T) {
	got := ExpandScope("@team", []string{"z", ".hidden", "a"})
	want := []string{"@team/.hidden", "@team/a", "@team/z"}
	if !reflect.DeepEqual(got, want) {
		t.Fatal(got)
	}
}
func TestReadScoped(t *testing.T) {
	dir := t.TempDir()
	var buf bytes.Buffer
	l := diag.NewLoggers(diag.Config{Env: map[string]string{"NODE_DEBUG": "rds"}, PID: 123, Stderr: &buf})
	names, e := ReadScoped(dir, l)
	if e != nil || len(names) != 0 {
		t.Fatal(names, e)
	}
	want := fmt.Sprintf("RDS 123: dir=%q, kids=[]\nRDS 123: scopes=[]\n", dir)
	if buf.String() != want {
		t.Fatal(buf.String())
	}
	if e = os.WriteFile(filepath.Join(dir, "@bad"), nil, 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = ReadScoped(dir, l); !errors.Is(e, syscall.ENOTDIR) {
		t.Fatal(e)
	}
}
