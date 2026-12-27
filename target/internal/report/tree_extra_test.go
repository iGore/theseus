package report

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"
)

func TestTreeKeysEnumeration(t *testing.T) {
	o := &TreeObject{Properties: []TreeProperty{{"10", 1}, {"2", 1}, {"x", 1}}}
	p, err := treeKeys(o)
	if err != nil || len(p) != 3 || p[0].Key != "2" || p[1].Key != "10" || p[2].Key != "x" {
		t.Fatalf("%v %v", p, err)
	}
	if p, err = treeKeys(&TreeObject{NullPrototype: true}); err != nil || len(p) != 0 {
		t.Fatal(p, err)
	}
	if _, err = treeKeys(&TreeObject{NullPrototype: true, Properties: []TreeProperty{{"x", 1}}}); err == nil {
		t.Fatal("missing error")
	}
	if p, err = treeKeys(&TreeObject{Properties: o.Properties, OwnProperty: func(string) bool { return false }}); err != nil || len(p) != 0 {
		t.Fatal(p, err)
	}
}

func TestTreeStringScalars(t *testing.T) {
	for _, tc := range []struct {
		v    any
		want string
	}{{Undefined{}, "undefined"}, {false, "false"}} {
		got, err := treeString(tc.v)
		if err != nil || got != tc.want {
			t.Fatalf("%q %v", got, err)
		}
	}
	if _, err := treeString(TreeSymbol{}); err == nil || err.Error() != "TypeError: Cannot convert a Symbol value to a string" {
		t.Fatal(err)
	}
}

func TestTreeTraversal(t *testing.T) {
	root := &TreeObject{}
	shared := &TreeObject{Properties: []TreeProperty{{"x", 1}}}
	left := &TreeObject{}
	right := &TreeObject{}
	root.Properties = []TreeProperty{{"left", left}, {"right", right}}
	left.Properties = []TreeProperty{{"parent", root}, {"self", left}, {"shared", shared}}
	right.Properties = []TreeProperty{{"shared", shared}}
	got, err := Tree(root)
	want := "├─ left\n│  ├─ parent (circular ref.)\n│  ├─ self (circular ref.)\n│  └─ shared\n│     └─ x: 1\n└─ right\n   └─ shared\n      └─ x: 1\n"
	if err != nil || got != want {
		t.Fatalf("%q %v", got, err)
	}
	arr := &TreeObject{Properties: []TreeProperty{{"1", Undefined{}}, {"2", nil}, {"extra", false}}}
	got, err = Tree(&TreeObject{Properties: []TreeProperty{{"a", arr}}})
	if err != nil || got != "└─ a\n   ├─ 1: undefined\n   ├─ 2\n   └─ extra: false\n" {
		t.Fatalf("%q %v", got, err)
	}
	got, err = Tree(&TreeObject{Properties: []TreeProperty{{"hasOwnProperty", "shadow"}, {"x", 1}}})
	if err == nil || got != "" {
		t.Fatalf("%q %v", got, err)
	}
}
func parseFixtureValue(t *testing.T, d *json.Decoder) any {
	t.Helper()
	tok, err := d.Token()
	if err != nil {
		t.Fatal(err)
	}
	switch v := tok.(type) {
	case json.Delim:
		obj := &TreeObject{}
		if v == '{' {
			for d.More() {
				key, err := d.Token()
				if err != nil {
					t.Fatal(err)
				}
				obj.Properties = append(obj.Properties, TreeProperty{key.(string), parseFixtureValue(t, d)})
			}
		} else {
			for i := 0; d.More(); i++ {
				obj.Properties = append(obj.Properties, TreeProperty{strconv.Itoa(i), parseFixtureValue(t, d)})
			}
		}
		if _, err = d.Token(); err != nil {
			t.Fatal(err)
		}
		return obj
	default:
		return v
	}
}
func TestTreeRealisticFixture(t *testing.T) {
	d := json.NewDecoder(strings.NewReader(fixtureJSON))
	root := parseFixtureValue(t, d)
	got, err := Tree(root)
	if err != nil || got != fixtureTree {
		t.Fatalf("tree mismatch: %v\n%q", err, got)
	}
}

const fixtureJSON = "{\n  \"alpha@1.0.0\": {\n    \"licenses\": \"MIT OR ISC\",\n    \"repository\": \"https://code.example/alpha\",\n    \"url\": \"https://author.example\",\n    \"email\": \"a@example.org\",\n    \"description\": \"n/a\",\n    \"audit\": \"checked\",\n    \"licenseModified\": \"no\",\n    \"path\": \"/scan/node_modules/alpha\",\n    \"licenseFile\": \"node_modules/alpha/LICENSE\",\n    \"licenseText\": \"Copyright (c) Alpha\\n\\nCopyright (c) Other\\n\\nLicense \\\"body\\\"\",\n    \"copyright\": \"Copyright (c) Alpha*\",\n    \"noticeFile\": \"node_modules/alpha/NOTICE.txt\"\n  },\n  \"app@1.0.0\": {\n    \"licenses\": \"MIT\",\n    \"description\": \"Root application\",\n    \"audit\": \"unset\",\n    \"licenseModified\": \"no\",\n    \"path\": \"/scan\"\n  },\n  \"beta@1.0.0\": {\n    \"licenses\": [\n      \"BSD-3-Clause\",\n      \"Public Domain\",\n      \"MIT\"\n    ],\n    \"url\": \"https://beta.example\",\n    \"description\": \"n/a\",\n    \"audit\": \"unset\",\n    \"licenseModified\": \"no\",\n    \"path\": \"/scan/node_modules/beta\"\n  },\n  \"deep@1.0.0\": {\n    \"licenses\": \"BSD-3-Clause\",\n    \"description\": \"n/a\",\n    \"audit\": \"unset\",\n    \"licenseModified\": \"no\",\n    \"path\": \"/scan/node_modules/alpha/node_modules/deep\"\n  },\n  \"devtool@1.0.0\": {\n    \"licenses\": \"ISC\",\n    \"description\": \"n/a\",\n    \"licenseModified\": \"no\",\n    \"path\": \"/scan/node_modules/devtool\"\n  },\n  \"gamma@1.0.0\": {\n    \"licenses\": \"UNLICENSED\",\n    \"private\": true,\n    \"description\": \"n/a\",\n    \"audit\": \"unset\",\n    \"licenseModified\": \"no\",\n    \"path\": \"/scan/node_modules/gamma\"\n  },\n  \"kappa@1.0.0\": {\n    \"licenses\": \"Apache*\",\n    \"description\": \"Apache License\",\n    \"audit\": \"unset\",\n    \"licenseModified\": \"no\",\n    \"path\": \"/scan/node_modules/kappa\",\n    \"licenseFile\": \"node_modules/kappa/README.md\",\n    \"licenseText\": \"Apache License\\n\\nAutomatic detection.\"\n  },\n  \"letter@1.0.0\": {\n    \"licenses\": \"Custom: MY-LICENSE.md\",\n    \"description\": \"n/a\",\n    \"audit\": \"unset\",\n    \"licenseModified\": \"no\",\n    \"path\": \"/scan/node_modules/letter\"\n  },\n  \"local@1.0.0\": {\n    \"licenses\": \"MIT*\",\n    \"description\": \"n/a\",\n    \"audit\": \"unset\",\n    \"licenseModified\": \"no\",\n    \"path\": \"/scan/node_modules/local\",\n    \"licenseFile\": \"node_modules/local/LICENSE\",\n    \"licenseText\": \"Permission is hereby granted, free of charge, to any\"\n  },\n  \"mono@1.0.0\": {\n    \"licenses\": \"UNKNOWN\",\n    \"description\": \"n/a\",\n    \"audit\": \"unset\",\n    \"licenseModified\": \"no\",\n    \"path\": \"/scan/node_modules/mono\"\n  },\n  \"shared@1.0.0\": {\n    \"licenses\": \"ISC\",\n    \"description\": \"n/a\",\n    \"audit\": \"unset\",\n    \"licenseModified\": \"no\",\n    \"path\": \"/scan/node_modules/shared\"\n  },\n  \"spare@1.0.0\": {\n    \"licenses\": \"Public Domain\",\n    \"description\": \"n/a\",\n    \"audit\": \"unset\",\n    \"licenseModified\": \"no\",\n    \"path\": \"/scan/node_modules/spare\"\n  },\n  \"theta@1.0.0\": {\n    \"licenses\": \"ISC*\",\n    \"description\": \"n/a\",\n    \"audit\": \"unset\",\n    \"licenseModified\": \"no\",\n    \"path\": \"/scan/node_modules/theta\"\n  }\n}"
const fixtureTree = "├─ alpha@1.0.0\n│  ├─ licenses: MIT OR ISC\n│  ├─ repository: https://code.example/alpha\n│  ├─ url: https://author.example\n│  ├─ email: a@example.org\n│  ├─ description: n/a\n│  ├─ audit: checked\n│  ├─ licenseModified: no\n│  ├─ path: /scan/node_modules/alpha\n│  ├─ licenseFile: node_modules/alpha/LICENSE\n│  ├─ licenseText: Copyright (c) Alpha\n\nCopyright (c) Other\n\nLicense \"body\"\n│  ├─ copyright: Copyright (c) Alpha*\n│  └─ noticeFile: node_modules/alpha/NOTICE.txt\n├─ app@1.0.0\n│  ├─ licenses: MIT\n│  ├─ description: Root application\n│  ├─ audit: unset\n│  ├─ licenseModified: no\n│  └─ path: /scan\n├─ beta@1.0.0\n│  ├─ licenses\n│  │  ├─ 0: BSD-3-Clause\n│  │  ├─ 1: Public Domain\n│  │  └─ 2: MIT\n│  ├─ url: https://beta.example\n│  ├─ description: n/a\n│  ├─ audit: unset\n│  ├─ licenseModified: no\n│  └─ path: /scan/node_modules/beta\n├─ deep@1.0.0\n│  ├─ licenses: BSD-3-Clause\n│  ├─ description: n/a\n│  ├─ audit: unset\n│  ├─ licenseModified: no\n│  └─ path: /scan/node_modules/alpha/node_modules/deep\n├─ devtool@1.0.0\n│  ├─ licenses: ISC\n│  ├─ description: n/a\n│  ├─ licenseModified: no\n│  └─ path: /scan/node_modules/devtool\n├─ gamma@1.0.0\n│  ├─ licenses: UNLICENSED\n│  ├─ private: true\n│  ├─ description: n/a\n│  ├─ audit: unset\n│  ├─ licenseModified: no\n│  └─ path: /scan/node_modules/gamma\n├─ kappa@1.0.0\n│  ├─ licenses: Apache*\n│  ├─ description: Apache License\n│  ├─ audit: unset\n│  ├─ licenseModified: no\n│  ├─ path: /scan/node_modules/kappa\n│  ├─ licenseFile: node_modules/kappa/README.md\n│  └─ licenseText: Apache License\n\nAutomatic detection.\n├─ letter@1.0.0\n│  ├─ licenses: Custom: MY-LICENSE.md\n│  ├─ description: n/a\n│  ├─ audit: unset\n│  ├─ licenseModified: no\n│  └─ path: /scan/node_modules/letter\n├─ local@1.0.0\n│  ├─ licenses: MIT*\n│  ├─ description: n/a\n│  ├─ audit: unset\n│  ├─ licenseModified: no\n│  ├─ path: /scan/node_modules/local\n│  ├─ licenseFile: node_modules/local/LICENSE\n│  └─ licenseText: Permission is hereby granted, free of charge, to any\n├─ mono@1.0.0\n│  ├─ licenses: UNKNOWN\n│  ├─ description: n/a\n│  ├─ audit: unset\n│  ├─ licenseModified: no\n│  └─ path: /scan/node_modules/mono\n├─ shared@1.0.0\n│  ├─ licenses: ISC\n│  ├─ description: n/a\n│  ├─ audit: unset\n│  ├─ licenseModified: no\n│  └─ path: /scan/node_modules/shared\n├─ spare@1.0.0\n│  ├─ licenses: Public Domain\n│  ├─ description: n/a\n│  ├─ audit: unset\n│  ├─ licenseModified: no\n│  └─ path: /scan/node_modules/spare\n└─ theta@1.0.0\n   ├─ licenses: ISC*\n   ├─ description: n/a\n   ├─ audit: unset\n   ├─ licenseModified: no\n   └─ path: /scan/node_modules/theta\n"
