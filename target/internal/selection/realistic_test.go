package selection

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"theseus/license-checker/internal/evidence"
	"theseus/license-checker/internal/installed"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/localfs"
	"theseus/license-checker/internal/records"
)

func fixtureJSON(v jsvalue.Value) string {
	switch v.Kind {
	case jsvalue.ObjectKind:
		p := []string{}
		for _, k := range v.Object.Keys() {
			x, _ := v.Object.Get(k)
			if x.Kind == jsvalue.UndefinedKind {
				continue
			}
			q, _ := json.Marshal(k)
			p = append(p, string(q)+":"+fixtureJSON(x))
		}
		return "{" + strings.Join(p, ",") + "}"
	case jsvalue.ArrayKind:
		p := []string{}
		for _, x := range v.Array {
			p = append(p, fixtureJSON(x))
		}
		return "[" + strings.Join(p, ",") + "]"
	case jsvalue.StringKind:
		q, _ := json.Marshal(v.Text)
		return string(q)
	case jsvalue.BooleanKind:
		if v.Boolean {
			return "true"
		}
		return "false"
	case jsvalue.NumberKind:
		return jsvalue.ToString(v)
	default:
		return "null"
	}
}
func realisticFixture(t *testing.T) *records.Set {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{"package.json": `{"name":"desk","version":"v1.0.0","repository":"org/desk","author":"Ada <ada@example.org> (https://ada.example)","url":{"web":"https://desk.example"},"license":"MIT OR ISC","dependencies":{"@team/a":"1.x","b":"1.x","c":"1.x","d":"1.x","e":"1.x","f":"1.x","g":"1.x","h":"1.x","i":"1.x","missing":"1.x"},"devDependencies":{"dev":"1.x"},"optionalDependencies":{"opt":"1.x"}}`, "node_modules/@team/a/package.json": `{"name":"@team/a","version":"1.0.0","license":{"name":"ISC"},"url":{"web":"https://a.example"},"dependencies":{"b":"1.x"}}`, "node_modules/b/package.json": `{"name":"b","version":"1.0.0","licenses":[{"type":"BSD-3-Clause","name":"ignore"}, "MIT"],"description":"B data"}`, "node_modules/c/package.json": `{"name":"c","version":"1.0.0","licenses":[{"type":"Public Domain"}]}`, "node_modules/d/package.json": `{"name":"d","version":"1.0.0","license":"See license in NOT-A-CANDIDATE.txt"}`, "node_modules/d/LICENSE": "Copyright D\r\nSecond line\r\n\r\nCopyright D\r\nSecond line\r\n\r\nCopyright Other\r\n\r\nApache License \"notice\"\r\n", "node_modules/d/NOTICE": "notice\n", "node_modules/e/package.json": `{"name":"e","version":"1.0.0","license":"unmatched text"}`, "node_modules/e/COPYING": "GNU GENERAL PUBLIC LICENSE\nVersion 2, test\n", "node_modules/f/package.json": `{"name":"f","version":"1.0.0","private":true,"license":"MIT"}`, "node_modules/g/package.json": `{"name":"g","version":"1.0.0"}`, "node_modules/g/Readme.md": "# G\n\nA report uses MIT terms.\n", "node_modules/g/LICENSE": "ISC\n", "node_modules/h/package.json": `{"name":"h","version":"1.0.0","license":"https://example.org/terms"}`, "node_modules/i/package.json": `{"name":"i","version":"1.0.0","license":"unmatched"}`, "node_modules/dev/package.json": `{"name":"dev","version":"1.0.0","license":"ISC","author":{"mail":"dev@example.org","web":"https://dev.example"}}`, "node_modules/extra/package.json": `{"name":"extra","version":"1.0.0","license":"BSD-2-Clause"}`}
	for p, b := range files {
		full := filepath.Join(dir, p)
		if e := os.MkdirAll(filepath.Dir(full), 0755); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(full, []byte(b), 0600); e != nil {
			t.Fatal(e)
		}
	}
	if e := os.Mkdir(filepath.Join(dir, "node_modules/e/LICENSE"), 0755); e != nil {
		t.Fatal(e)
	}
	n, e := new(installed.Resolver).Resolve(dir, installed.Options{Dev: true})
	if e != nil {
		t.Fatal(e)
	}
	schema := jsvalue.ParseJSON([]byte(`{"name":"none","description":"n/a","licenseModified":"no","path":false,"licenseText":"none","copyright":"none"}`))
	a := records.Assembler{Collector: evidence.Collector{FS: localfs.OS{}}}
	s, e := a.Assemble(n, records.Options{Schema: schema, Root: dir, Relative: true})
	if e != nil {
		t.Fatal(e)
	}
	return s
}
func TestRealisticSelection(t *testing.T) {
	keysOrError := func(r Result, err error) ([]string, error) {
		if err != nil {
			return nil, err
		}
		if r.Records == nil {
			return nil, errors.New("selection returned nil records")
		}
		return r.Records.Keys(), nil
	}
	if _, err := keysOrError(Result{}, errors.New("boom")); err == nil || err.Error() != "boom" {
		t.Fatalf("simulated failure: %v", err)
	}
	s := realisticFixture(t)
	r, e := (Selector{}).Select(s, nil, Options{})
	keys, err := keysOrError(r, e)
	if err != nil {
		t.Fatal(err)
	}
	if r.Pending != nil {
		t.Fatal(r.Pending)
	}
	var lines []string
	for _, k := range keys {
		o, _ := r.Records.Get(k)
		lines = append(lines, k+" "+fixtureJSON(jsvalue.ObjectValue(o)))
	}
	want := `@team/a@1.0.0 {"licenses":"ISC","url":"https://a.example","name":"@team/a","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
b@1.0.0 {"licenses":["BSD-3-Clause","MIT"],"name":"b","description":"B data","licenseModified":"no","licenseText":"none","copyright":"none"}
c@1.0.0 {"licenses":"Public Domain","name":"c","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
d@1.0.0 {"licenses":"Apache*","name":"d","description":"n/a","licenseModified":"no","licenseText":"Copyright D\r\nSecond line\r\n\r\nCopyright D\r\nSecond line\r\n\r\nCopyright Other\r\n\r\nApache License \"notice\"","copyright":"Copyright D. Second line*","licenseFile":"node_modules/d/LICENSE","noticeFile":"node_modules/d/NOTICE"}
desk@1.0.0 {"licenses":"MIT OR ISC","repository":"https://github.com/org/desk","url":"https://ada.example","publisher":"Ada","email":"ada@example.org","name":"desk","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
dev@1.0.0 {"licenses":"ISC","email":"dev@example.org","url":"https://dev.example","name":"dev","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
e@1.0.0 {"licenses":"GPL-2.0*","name":"e","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
extra@1.0.0 {"licenses":"BSD-2-Clause","name":"extra","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
f@1.0.0 {"licenses":"UNLICENSED","private":true,"name":"f","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
g@1.0.0 {"licenses":"MIT*","name":"g","description":"A report uses MIT terms.","licenseModified":"no","licenseText":"ISC","copyright":"none","licenseFile":"node_modules/g/LICENSE"}
h@1.0.0 {"licenses":"Custom: https://example.org/terms","name":"h","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
i@1.0.0 {"licenses":"UNKNOWN","name":"i","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}`
	if strings.Join(lines, "\n") != want {
		t.Fatalf("got:\n%s\nwant:\n%s", strings.Join(lines, "\n"), want)
	}
	for _, tc := range []struct {
		exclude string
		want    []string
	}{{"BSD", []string{"@team/a@1.0.0", "c@1.0.0", "d@1.0.0", "desk@1.0.0", "dev@1.0.0", "e@1.0.0", "f@1.0.0", "g@1.0.0", "h@1.0.0", "i@1.0.0"}}, {"MIT, BSD, Public Domain", []string{"@team/a@1.0.0", "d@1.0.0", "dev@1.0.0", "e@1.0.0", "f@1.0.0", "h@1.0.0", "i@1.0.0"}}, {"Apache-1.1+", []string{"@team/a@1.0.0", "b@1.0.0", "c@1.0.0", "desk@1.0.0", "dev@1.0.0", "e@1.0.0", "extra@1.0.0", "f@1.0.0", "g@1.0.0", "h@1.0.0", "i@1.0.0"}}, {"(GPL-2.0+)", []string{"@team/a@1.0.0", "b@1.0.0", "c@1.0.0", "d@1.0.0", "desk@1.0.0", "dev@1.0.0", "extra@1.0.0", "f@1.0.0", "g@1.0.0", "h@1.0.0", "i@1.0.0"}}} {
		r, e := (Selector{}).Select(realisticFixture(t), nil, Options{Exclude: tc.exclude})
		keys, err := keysOrError(r, e)
		if err != nil {
			t.Fatalf("%s: %v", tc.exclude, err)
		}
		if !reflect.DeepEqual(keys, tc.want) {
			t.Fatalf("%s: %v", tc.exclude, keys)
		}
	}
	for _, values := range [][]jsvalue.Value{{jsvalue.String("BSD-3-Clause"), jsvalue.String("UNKNOWN")}, {jsvalue.String("UNKNOWN"), jsvalue.String("BSD-3-Clause")}} {
		in := realisticFixture(t)
		b, _ := in.Get("b@1.0.0")
		b.Set("licenses", jsvalue.Array(values))
		r, e := (Selector{}).Select(in, nil, Options{Exclude: "BSD"})
		keys, err := keysOrError(r, e)
		if err != nil {
			t.Fatal(err)
		}
		v, _ := b.Get("licenses")
		if !reflect.DeepEqual(v.Array, values) || len(keys) != 11 {
			t.Fatalf("%v %v", keys, v)
		}
		if _, ok := r.Records.Get("b@1.0.0"); !ok {
			t.Fatal("b missing")
		}
	}
}
