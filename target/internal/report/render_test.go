package report

import (
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

const fixtureCSV = "\"module name\",\"name\",\"description\",\"licenseModified\",\"path\",\"licenseText\",\"copyright\"\n\"@team/a@1.0.0\",\"@team/a\",\"n/a\",\"no\",\"undefined\",\"none\",\"none\"\n\"b@1.0.0\",\"b\",\"B data\",\"no\",\"undefined\",\"none\",\"none\"\n\"c@1.0.0\",\"c\",\"n/a\",\"no\",\"undefined\",\"none\",\"none\"\n\"d@1.0.0\",\"d\",\"n/a\",\"no\",\"undefined\",\"Copyright D Second line  Copyright D Second line  Copyright Other  Apache License 'notice'\",\"Copyright D. Second line*\"\n\"desk@1.0.0\",\"desk\",\"n/a\",\"no\",\"undefined\",\"none\",\"none\"\n\"dev@1.0.0\",\"dev\",\"n/a\",\"no\",\"undefined\",\"none\",\"none\"\n\"e@1.0.0\",\"e\",\"n/a\",\"no\",\"undefined\",\"none\",\"none\"\n\"extra@1.0.0\",\"extra\",\"n/a\",\"no\",\"undefined\",\"none\",\"none\"\n\"f@1.0.0\",\"f\",\"n/a\",\"no\",\"undefined\",\"none\",\"none\"\n\"g@1.0.0\",\"g\",\"A report uses MIT terms.\",\"no\",\"undefined\",\"ISC\",\"none\"\n\"h@1.0.0\",\"h\",\"n/a\",\"no\",\"undefined\",\"none\",\"none\"\n\"i@1.0.0\",\"i\",\"n/a\",\"no\",\"undefined\",\"none\",\"none\""
const fixtureMarkdown = " - **[@team/a@1.0.0](undefined)**\n    - name: @team/a\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none\n - **[b@1.0.0](undefined)**\n    - name: b\n    - description: B data\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none\n - **[c@1.0.0](undefined)**\n    - name: c\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none\n - **[d@1.0.0](undefined)**\n    - name: d\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: Copyright D\r\nSecond line\r\n\r\nCopyright D\r\nSecond line\r\n\r\nCopyright Other\r\n\r\nApache License \"notice\"\n    - copyright: Copyright D. Second line*\n - **[desk@1.0.0](https://github.com/org/desk)**\n    - name: desk\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none\n - **[dev@1.0.0](undefined)**\n    - name: dev\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none\n - **[e@1.0.0](undefined)**\n    - name: e\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none\n - **[extra@1.0.0](undefined)**\n    - name: extra\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none\n - **[f@1.0.0](undefined)**\n    - name: f\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none\n - **[g@1.0.0](undefined)**\n    - name: g\n    - description: A report uses MIT terms.\n    - licenseModified: no\n    - path: undefined\n    - licenseText: ISC\n    - copyright: none\n - **[h@1.0.0](undefined)**\n    - name: h\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none\n - **[i@1.0.0](undefined)**\n    - name: i\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none\n"

func fixtureRows() *records.Set {
	v := jsvalue.ParseJSON([]byte(fixtureJSON))
	r := records.NewSet()
	for _, k := range v.Object.Keys() {
		x, _ := v.Object.Get(k)
		r.Set(k, x.Object)
	}
	return r
}
func TestRender(t *testing.T) {
	r := Renderer{}
	for _, tc := range []struct {
		opts Options
		want string
	}{{Options{JSON: true, CSV: true}, "{}\n"}, {Options{CSV: true, Markdown: true}, "\"module name\",\"license\",\"repository\""}, {Options{Markdown: true}, "\n"}, {Options{}, ""}, {Options{Summary: true}, ""}} {
		got, e := r.Render(records.NewSet(), tc.opts, jsvalue.Undefined())
		if e != nil || got != tc.want {
			t.Fatalf("%+v: %q %v", tc.opts, got, e)
		}
	}
	schema := jsvalue.NewObject()
	for _, k := range []string{"name", "description", "licenseModified", "path", "licenseText", "copyright"} {
		schema.Set(k, jsvalue.Bool(true))
	}
	for _, tc := range []struct {
		opts Options
		want string
	}{{Options{JSON: true}, fixtureJSON}, {Options{CSV: true}, fixtureCSV}, {Options{Markdown: true}, fixtureMarkdown}, {Options{}, fixtureTree}, {Options{Summary: true}, fixtureSummary}} {
		rows := fixtureRows()
		if tc.opts.CSV {
			d, _ := rows.Get("d@1.0.0")
			d.Set("licenseText", jsvalue.String("Copyright D Second line  Copyright D Second line  Copyright Other  Apache License 'notice'"))
		}
		got, e := r.Render(rows, tc.opts, jsvalue.ObjectValue(schema))
		if e != nil || got != tc.want {
			t.Errorf("%+v: got %q; error %v", tc.opts, got, e)
		}
	}
}
