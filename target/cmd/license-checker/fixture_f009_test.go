package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func scanFixtureF009(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"package.json":                                      `{"name":"app","version":"1.0.0","description":"Root application","license":"MIT","dependencies":{"alpha":"1.0.0","beta":"1.0.0","gamma":"1.0.0","kappa":"1.0.0","letter":"1.0.0","local":"1.0.0","mono":"1.0.0","theta":"1.0.0","unmet":"1.0.0"},"devDependencies":{"devtool":"1.0.0"},"optionalDependencies":{"ghost":"1.0.0"}}` + "\n",
		"format.json":                                       `{"description":"n/a","audit":"unset","licenseModified":"no","publisher":false}` + "\n",
		"node_modules/alpha/package.json":                   `{"name":"alpha","version":"1.0.0","repository":{"type":"git","url":"https://code.example/alpha.git"},"url":{"web":"https://web.example/alpha"},"author":"A. Dev <a@example.org> (https://author.example)","license":"MIT OR ISC","licenses":["BSD-3-Clause"],"audit":"checked","dependencies":{"alpha":"*","deep":"1.0.0","shared":"1.0.0"}}` + "\n",
		"node_modules/alpha/LICENSE":                        "Copyright (c) Alpha\n\nCopyright (c) Other\n\nLicense \"body\"\n",
		"node_modules/alpha/NOTICE.txt":                     "Alpha notices\n",
		"node_modules/alpha/node_modules/deep/package.json": `{"name":"deep","version":"1.0.0","license":{"name":"BSD-3-Clause"}}` + "\n",
		"node_modules/beta/package.json":                    `{"name":"beta","version":"1.0.0","url":{"web":"https://beta.example"},"licenses":[{"type":"BSD-3-Clause","url":"https://ignored.example"},{"name":"Public Domain"},"MIT"]}` + "\n",
		"node_modules/devtool/package.json":                 `{"name":"devtool","version":"1.0.0","licenses":[{"type":"ISC"}],"audit":9}` + "\n",
		"node_modules/gamma/package.json":                   `{"name":"gamma","version":"1.0.0","private":true,"license":"Apache-2.0"}` + "\n",
		"node_modules/kappa/package.json":                   `{"name":"kappa","version":"1.0.0"}` + "\n",
		"node_modules/kappa/README.md":                      "Apache License\n\nAutomatic detection.\n",
		"node_modules/letter/package.json":                  `{"name":"letter","version":"1.0.0","license":"See license in MY-LICENSE.md"}` + "\n",
		"node_modules/local/package.json":                   `{"name":"local","version":"1.0.0","license":"https://license.example/terms"}` + "\n",
		"node_modules/local/LICENSE":                        "Permission is hereby granted, free of charge, to any\n",
		"node_modules/mono/package.json":                    `{"name":"mono","version":"1.0.0","license":"unrecognized terms"}` + "\n",
		"node_modules/shared/package.json":                  `{"name":"shared","version":"1.0.0","license":{"type":"ISC"}}` + "\n",
		"node_modules/spare/package.json":                   `{"name":"spare","version":"1.0.0","license":"Public Domain"}` + "\n",
		"node_modules/theta/package.json":                   `{"name":"theta","version":"1.0.0","license":"unknown declaration"}` + "\n",
		"node_modules/theta/COPYING":                        "The ISC License\n",
	}
	for name, body := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(dir, "node_modules/theta/LICENSE"), 0755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func specReportF009(t *testing.T, heading string, newline bool, root string) string {
	t.Helper()
	data, err := os.ReadFile("../../../specs/report-rendering/SPEC.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	i := strings.Index(text, heading)
	if i < 0 {
		t.Fatal(heading)
	}
	text = text[i:]
	i = strings.Index(text, "```")
	if i < 0 {
		t.Fatal(heading)
	}
	text = text[i+3:]
	i = strings.IndexByte(text, '\n')
	if i < 0 {
		t.Fatal(heading)
	}
	text = text[i+1:]
	i = strings.Index(text, "\n```")
	if i < 0 {
		t.Fatal(heading)
	}
	text = text[:i]
	if newline {
		text += "\n"
	}
	return strings.ReplaceAll(text, "/scan", root)
}
