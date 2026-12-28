package report

import (
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

const fixtureJSON = "{\n  \"@team/a@1.0.0\": {\n    \"licenses\": \"ISC\",\n    \"url\": \"https://a.example\",\n    \"name\": \"@team/a\",\n    \"description\": \"n/a\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"none\",\n    \"copyright\": \"none\"\n  },\n  \"b@1.0.0\": {\n    \"licenses\": [\n      \"BSD-3-Clause\",\n      \"MIT\"\n    ],\n    \"name\": \"b\",\n    \"description\": \"B data\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"none\",\n    \"copyright\": \"none\"\n  },\n  \"c@1.0.0\": {\n    \"licenses\": \"Public Domain\",\n    \"name\": \"c\",\n    \"description\": \"n/a\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"none\",\n    \"copyright\": \"none\"\n  },\n  \"d@1.0.0\": {\n    \"licenses\": \"Apache*\",\n    \"name\": \"d\",\n    \"description\": \"n/a\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"Copyright D\\r\\nSecond line\\r\\n\\r\\nCopyright D\\r\\nSecond line\\r\\n\\r\\nCopyright Other\\r\\n\\r\\nApache License \\\"notice\\\"\",\n    \"copyright\": \"Copyright D. Second line*\",\n    \"licenseFile\": \"node_modules/d/LICENSE\",\n    \"noticeFile\": \"node_modules/d/NOTICE\"\n  },\n  \"desk@1.0.0\": {\n    \"licenses\": \"MIT OR ISC\",\n    \"repository\": \"https://github.com/org/desk\",\n    \"url\": \"https://ada.example\",\n    \"publisher\": \"Ada\",\n    \"email\": \"ada@example.org\",\n    \"name\": \"desk\",\n    \"description\": \"n/a\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"none\",\n    \"copyright\": \"none\"\n  },\n  \"dev@1.0.0\": {\n    \"licenses\": \"ISC\",\n    \"email\": \"dev@example.org\",\n    \"url\": \"https://dev.example\",\n    \"name\": \"dev\",\n    \"description\": \"n/a\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"none\",\n    \"copyright\": \"none\"\n  },\n  \"e@1.0.0\": {\n    \"licenses\": \"GPL-2.0*\",\n    \"name\": \"e\",\n    \"description\": \"n/a\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"none\",\n    \"copyright\": \"none\"\n  },\n  \"extra@1.0.0\": {\n    \"licenses\": \"BSD-2-Clause\",\n    \"name\": \"extra\",\n    \"description\": \"n/a\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"none\",\n    \"copyright\": \"none\"\n  },\n  \"f@1.0.0\": {\n    \"licenses\": \"UNLICENSED\",\n    \"private\": true,\n    \"name\": \"f\",\n    \"description\": \"n/a\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"none\",\n    \"copyright\": \"none\"\n  },\n  \"g@1.0.0\": {\n    \"licenses\": \"MIT*\",\n    \"name\": \"g\",\n    \"description\": \"A report uses MIT terms.\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"ISC\",\n    \"copyright\": \"none\",\n    \"licenseFile\": \"node_modules/g/LICENSE\"\n  },\n  \"h@1.0.0\": {\n    \"licenses\": \"Custom: https://example.org/terms\",\n    \"name\": \"h\",\n    \"description\": \"n/a\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"none\",\n    \"copyright\": \"none\"\n  },\n  \"i@1.0.0\": {\n    \"licenses\": \"UNKNOWN\",\n    \"name\": \"i\",\n    \"description\": \"n/a\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"none\",\n    \"copyright\": \"none\"\n  }\n}\n"
const fixtureTree = "├─ @team/a@1.0.0\n│  ├─ licenses: ISC\n│  ├─ url: https://a.example\n│  ├─ name: @team/a\n│  ├─ description: n/a\n│  ├─ licenseModified: no\n│  ├─ licenseText: none\n│  └─ copyright: none\n├─ b@1.0.0\n│  ├─ licenses\n│  │  ├─ 0: BSD-3-Clause\n│  │  └─ 1: MIT\n│  ├─ name: b\n│  ├─ description: B data\n│  ├─ licenseModified: no\n│  ├─ licenseText: none\n│  └─ copyright: none\n├─ c@1.0.0\n│  ├─ licenses: Public Domain\n│  ├─ name: c\n│  ├─ description: n/a\n│  ├─ licenseModified: no\n│  ├─ licenseText: none\n│  └─ copyright: none\n├─ d@1.0.0\n│  ├─ licenses: Apache*\n│  ├─ name: d\n│  ├─ description: n/a\n│  ├─ licenseModified: no\n│  ├─ licenseText: Copyright D\r\nSecond line\r\n\r\nCopyright D\r\nSecond line\r\n\r\nCopyright Other\r\n\r\nApache License \"notice\"\n│  ├─ copyright: Copyright D. Second line*\n│  ├─ licenseFile: node_modules/d/LICENSE\n│  └─ noticeFile: node_modules/d/NOTICE\n├─ desk@1.0.0\n│  ├─ licenses: MIT OR ISC\n│  ├─ repository: https://github.com/org/desk\n│  ├─ url: https://ada.example\n│  ├─ publisher: Ada\n│  ├─ email: ada@example.org\n│  ├─ name: desk\n│  ├─ description: n/a\n│  ├─ licenseModified: no\n│  ├─ licenseText: none\n│  └─ copyright: none\n├─ dev@1.0.0\n│  ├─ licenses: ISC\n│  ├─ email: dev@example.org\n│  ├─ url: https://dev.example\n│  ├─ name: dev\n│  ├─ description: n/a\n│  ├─ licenseModified: no\n│  ├─ licenseText: none\n│  └─ copyright: none\n├─ e@1.0.0\n│  ├─ licenses: GPL-2.0*\n│  ├─ name: e\n│  ├─ description: n/a\n│  ├─ licenseModified: no\n│  ├─ licenseText: none\n│  └─ copyright: none\n├─ extra@1.0.0\n│  ├─ licenses: BSD-2-Clause\n│  ├─ name: extra\n│  ├─ description: n/a\n│  ├─ licenseModified: no\n│  ├─ licenseText: none\n│  └─ copyright: none\n├─ f@1.0.0\n│  ├─ licenses: UNLICENSED\n│  ├─ private: true\n│  ├─ name: f\n│  ├─ description: n/a\n│  ├─ licenseModified: no\n│  ├─ licenseText: none\n│  └─ copyright: none\n├─ g@1.0.0\n│  ├─ licenses: MIT*\n│  ├─ name: g\n│  ├─ description: A report uses MIT terms.\n│  ├─ licenseModified: no\n│  ├─ licenseText: ISC\n│  ├─ copyright: none\n│  └─ licenseFile: node_modules/g/LICENSE\n├─ h@1.0.0\n│  ├─ licenses: Custom: https://example.org/terms\n│  ├─ name: h\n│  ├─ description: n/a\n│  ├─ licenseModified: no\n│  ├─ licenseText: none\n│  └─ copyright: none\n└─ i@1.0.0\n   ├─ licenses: UNKNOWN\n   ├─ name: i\n   ├─ description: n/a\n   ├─ licenseModified: no\n   ├─ licenseText: none\n   └─ copyright: none\n"
const fixtureSummary = "├─ ISC: 2\n├─ BSD-3-Clause,MIT: 1\n├─ Public Domain: 1\n├─ Apache*: 1\n├─ MIT OR ISC: 1\n├─ GPL-2.0*: 1\n├─ BSD-2-Clause: 1\n├─ UNLICENSED: 1\n├─ MIT*: 1\n├─ Custom: https://example.org/terms: 1\n└─ UNKNOWN: 1\n"

func TestRealisticOutputs(t *testing.T) {
	v := jsvalue.ParseJSON([]byte(fixtureJSON))
	if v.Object == nil {
		t.Fatal("bad fixture")
	}
	r := records.NewSet()
	for _, k := range v.Object.Keys() {
		x, _ := v.Object.Get(k)
		r.Set(k, x.Object)
	}
	j, e := AsJSON(r)
	if e != nil || j != fixtureJSON {
		t.Fatalf("JSON mismatch %v", e)
	}
	tree, e := AsTree(v)
	if e != nil || tree != fixtureTree {
		t.Fatalf("tree mismatch %v", e)
	}
	sum, e := AsSummary(r)
	if e != nil || sum != fixtureSummary {
		t.Fatalf("summary mismatch %v", e)
	}
}
