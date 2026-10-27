package render

import (
	"testing"
	"theseus.local/licensechecker/model"
)

func TestRecordedFragmentsG002ThroughG006(t *testing.T) {
	r := model.NewObject()
	o := model.NewObject()
	o.Set("licenses", model.String("ISC"))
	o.Set("repository", model.String("https://github.com/isaacs/abbrev-js"))
	o.Set("name", model.String("abbrev"))
	o.Set("description", model.String("Like ruby's abbrev module, but in js"))
	o.Set("pewpew", model.String("<<Should Never be set>>"))
	r.Set("abbrev@1.0.9", model.ObjectValue(o))
	format := model.NewObject()
	for _, k := range []string{"name", "description", "pewpew"} {
		format.Set(k, model.Bool(false))
	}
	for _, tt := range []struct {
		name           string
		format, prefix model.Value
		want           string
	}{
		{"G002", model.Undefined(), model.Undefined(), "\"module name\",\"license\",\"repository\"\n\"abbrev@1.0.9\",\"ISC\",\"https://github.com/isaacs/abbrev-js\""},
		{"G003", model.ObjectValue(format), model.Undefined(), "\"module name\",\"name\",\"description\",\"pewpew\"\n\"abbrev@1.0.9\",\"abbrev\",\"Like ruby's abbrev module, but in js\",\"<<Should Never be set>>\""},
		{"G004", model.ObjectValue(format), model.String("main-module"), "\"component\",\"module name\",\"name\",\"description\",\"pewpew\"\n\"main-module\",\"abbrev@1.0.9\",\"abbrev\",\"Like ruby's abbrev module, but in js\",\"<<Should Never be set>>\""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s, e := AsCSV(r, tt.format, tt.prefix)
			if e != nil || s != tt.want {
				t.Fatalf("%q %v want %q", s, e, tt.want)
			}
		})
	}
	s, e := AsMarkdown(r, model.Undefined())
	if e != nil || s != "[abbrev@1.0.9](https://github.com/isaacs/abbrev-js) - ISC" {
		t.Fatalf("G005 %q %v", s, e)
	}
	s, e = AsMarkdown(r, model.ObjectValue(format))
	want := " - **[abbrev@1.0.9](https://github.com/isaacs/abbrev-js)**\n    - name: abbrev\n    - description: Like ruby's abbrev module, but in js\n    - pewpew: <<Should Never be set>>"
	if e != nil || s != want {
		t.Fatalf("G005 custom %q %v", s, e)
	}
	r = model.NewObject()
	r.Set("foo", model.ObjectValue(model.NewObject()))
	s, e = AsCSV(r, model.Undefined(), model.Undefined())
	if e != nil || s != "\"module name\",\"license\",\"repository\"\n\"foo\",\"\",\"\"" {
		t.Fatalf("G006 %q %v", s, e)
	}
}
