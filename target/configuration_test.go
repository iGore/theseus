package licensechecker_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	checker "theseus.local/licensechecker"
	"theseus.local/licensechecker/model"
)

func TestPublicParseJSONValueChannelAndCWD(t *testing.T) {
	root := t.TempDir()
	var out, stderr bytes.Buffer
	c := checker.New(checker.Environment{CWD: root, Stdout: &out, Stderr: &stderr})
	for _, tt := range []struct {
		text string
		kind model.Kind
	}{
		{`null`, model.NullKind}, {`false`, model.BoolKind}, {`0`, model.NumberKind}, {`""`, model.StringKind}, {`[]`, model.ArrayKind}, {`{}`, model.ObjectKind}, {`{"2":1,"x":[null,true]}`, model.ObjectKind}, {`bad`, model.ErrorKind},
	} {
		if err := os.WriteFile(filepath.Join(root, "format.json"), []byte(tt.text), 0600); err != nil {
			t.Fatal(err)
		}
		if v := c.ParseJSON(model.String("format.json")); v.Kind() != tt.kind {
			t.Fatalf("%s: %v", tt.text, v.Kind())
		}
	}
	for _, path := range []model.Value{model.Undefined(), model.Null(), model.Number(0), model.String("missing.json"), model.String("")} {
		v := c.ParseJSON(path)
		if v.Kind() != model.ErrorKind {
			t.Fatal("error not data", v)
		}
		if path.Kind() != model.StringKind {
			message, err := model.Property(v, "message")
			if err != nil || message.String() != "did not specify a path" {
				t.Fatal(message, err)
			}
		}
	}
	if out.Len() != 0 || stderr.Len() != 0 {
		t.Fatal("configuration emitted diagnostics")
	}
}
