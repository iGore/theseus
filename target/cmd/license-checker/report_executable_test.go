package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
)

const specJSON = "{\n  \"@team/a@1.0.0\": {\n    \"licenses\": \"ISC\",\n    \"url\": \"https://a.example\",\n    \"name\": \"@team/a\",\n    \"description\": \"n/a\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"none\",\n    \"copyright\": \"none\"\n  },\n  \"b@1.0.0\": {\n    \"licenses\": [\n      \"BSD-3-Clause\",\n      \"MIT\"\n    ],\n    \"name\": \"b\",\n    \"description\": \"B data\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"none\",\n    \"copyright\": \"none\"\n  },\n  \"c@1.0.0\": {\n    \"licenses\": \"Public Domain\",\n    \"name\": \"c\",\n    \"description\": \"n/a\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"none\",\n    \"copyright\": \"none\"\n  },\n  \"d@1.0.0\": {\n    \"licenses\": \"Apache*\",\n    \"name\": \"d\",\n    \"description\": \"n/a\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"Copyright D\\r\\nSecond line\\r\\n\\r\\nCopyright D\\r\\nSecond line\\r\\n\\r\\nCopyright Other\\r\\n\\r\\nApache License \\\"notice\\\"\",\n    \"copyright\": \"Copyright D. Second line*\",\n    \"licenseFile\": \"node_modules/d/LICENSE\",\n    \"noticeFile\": \"node_modules/d/NOTICE\"\n  },\n  \"desk@1.0.0\": {\n    \"licenses\": \"MIT OR ISC\",\n    \"repository\": \"https://github.com/org/desk\",\n    \"url\": \"https://ada.example\",\n    \"publisher\": \"Ada\",\n    \"email\": \"ada@example.org\",\n    \"name\": \"desk\",\n    \"description\": \"n/a\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"none\",\n    \"copyright\": \"none\"\n  },\n  \"dev@1.0.0\": {\n    \"licenses\": \"ISC\",\n    \"email\": \"dev@example.org\",\n    \"url\": \"https://dev.example\",\n    \"name\": \"dev\",\n    \"description\": \"n/a\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"none\",\n    \"copyright\": \"none\"\n  },\n  \"e@1.0.0\": {\n    \"licenses\": \"GPL-2.0*\",\n    \"name\": \"e\",\n    \"description\": \"n/a\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"none\",\n    \"copyright\": \"none\"\n  },\n  \"extra@1.0.0\": {\n    \"licenses\": \"BSD-2-Clause\",\n    \"name\": \"extra\",\n    \"description\": \"n/a\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"none\",\n    \"copyright\": \"none\"\n  },\n  \"f@1.0.0\": {\n    \"licenses\": \"UNLICENSED\",\n    \"private\": true,\n    \"name\": \"f\",\n    \"description\": \"n/a\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"none\",\n    \"copyright\": \"none\"\n  },\n  \"g@1.0.0\": {\n    \"licenses\": \"MIT*\",\n    \"name\": \"g\",\n    \"description\": \"A report uses MIT terms.\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"ISC\",\n    \"copyright\": \"none\",\n    \"licenseFile\": \"node_modules/g/LICENSE\"\n  },\n  \"h@1.0.0\": {\n    \"licenses\": \"Custom: https://example.org/terms\",\n    \"name\": \"h\",\n    \"description\": \"n/a\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"none\",\n    \"copyright\": \"none\"\n  },\n  \"i@1.0.0\": {\n    \"licenses\": \"UNKNOWN\",\n    \"name\": \"i\",\n    \"description\": \"n/a\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"none\",\n    \"copyright\": \"none\"\n  }\n}\n"
const specCSV = "\"module name\",\"name\",\"description\",\"licenseModified\",\"path\",\"licenseText\",\"copyright\"\n\"@team/a@1.0.0\",\"@team/a\",\"n/a\",\"no\",\"undefined\",\"none\",\"none\"\n\"b@1.0.0\",\"b\",\"B data\",\"no\",\"undefined\",\"none\",\"none\"\n\"c@1.0.0\",\"c\",\"n/a\",\"no\",\"undefined\",\"none\",\"none\"\n\"d@1.0.0\",\"d\",\"n/a\",\"no\",\"undefined\",\"Copyright D Second line  Copyright D Second line  Copyright Other  Apache License 'notice'\",\"Copyright D. Second line*\"\n\"desk@1.0.0\",\"desk\",\"n/a\",\"no\",\"undefined\",\"none\",\"none\"\n\"dev@1.0.0\",\"dev\",\"n/a\",\"no\",\"undefined\",\"none\",\"none\"\n\"e@1.0.0\",\"e\",\"n/a\",\"no\",\"undefined\",\"none\",\"none\"\n\"extra@1.0.0\",\"extra\",\"n/a\",\"no\",\"undefined\",\"none\",\"none\"\n\"f@1.0.0\",\"f\",\"n/a\",\"no\",\"undefined\",\"none\",\"none\"\n\"g@1.0.0\",\"g\",\"A report uses MIT terms.\",\"no\",\"undefined\",\"ISC\",\"none\"\n\"h@1.0.0\",\"h\",\"n/a\",\"no\",\"undefined\",\"none\",\"none\"\n\"i@1.0.0\",\"i\",\"n/a\",\"no\",\"undefined\",\"none\",\"none\""
const specMarkdown = " - **[@team/a@1.0.0](undefined)**\n    - name: @team/a\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none\n - **[b@1.0.0](undefined)**\n    - name: b\n    - description: B data\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none\n - **[c@1.0.0](undefined)**\n    - name: c\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none\n - **[d@1.0.0](undefined)**\n    - name: d\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: Copyright D\r\nSecond line\r\n\r\nCopyright D\r\nSecond line\r\n\r\nCopyright Other\r\n\r\nApache License \"notice\"\n    - copyright: Copyright D. Second line*\n - **[desk@1.0.0](https://github.com/org/desk)**\n    - name: desk\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none\n - **[dev@1.0.0](undefined)**\n    - name: dev\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none\n - **[e@1.0.0](undefined)**\n    - name: e\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none\n - **[extra@1.0.0](undefined)**\n    - name: extra\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none\n - **[f@1.0.0](undefined)**\n    - name: f\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none\n - **[g@1.0.0](undefined)**\n    - name: g\n    - description: A report uses MIT terms.\n    - licenseModified: no\n    - path: undefined\n    - licenseText: ISC\n    - copyright: none\n - **[h@1.0.0](undefined)**\n    - name: h\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none\n - **[i@1.0.0](undefined)**\n    - name: i\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none\n"
const specTree = "├─ @team/a@1.0.0\n│  ├─ licenses: ISC\n│  ├─ url: https://a.example\n│  ├─ name: @team/a\n│  ├─ description: n/a\n│  ├─ licenseModified: no\n│  ├─ licenseText: none\n│  └─ copyright: none\n├─ b@1.0.0\n│  ├─ licenses\n│  │  ├─ 0: BSD-3-Clause\n│  │  └─ 1: MIT\n│  ├─ name: b\n│  ├─ description: B data\n│  ├─ licenseModified: no\n│  ├─ licenseText: none\n│  └─ copyright: none\n├─ c@1.0.0\n│  ├─ licenses: Public Domain\n│  ├─ name: c\n│  ├─ description: n/a\n│  ├─ licenseModified: no\n│  ├─ licenseText: none\n│  └─ copyright: none\n├─ d@1.0.0\n│  ├─ licenses: Apache*\n│  ├─ name: d\n│  ├─ description: n/a\n│  ├─ licenseModified: no\n│  ├─ licenseText: Copyright D\r\nSecond line\r\n\r\nCopyright D\r\nSecond line\r\n\r\nCopyright Other\r\n\r\nApache License \"notice\"\n│  ├─ copyright: Copyright D. Second line*\n│  ├─ licenseFile: node_modules/d/LICENSE\n│  └─ noticeFile: node_modules/d/NOTICE\n├─ desk@1.0.0\n│  ├─ licenses: MIT OR ISC\n│  ├─ repository: https://github.com/org/desk\n│  ├─ url: https://ada.example\n│  ├─ publisher: Ada\n│  ├─ email: ada@example.org\n│  ├─ name: desk\n│  ├─ description: n/a\n│  ├─ licenseModified: no\n│  ├─ licenseText: none\n│  └─ copyright: none\n├─ dev@1.0.0\n│  ├─ licenses: ISC\n│  ├─ email: dev@example.org\n│  ├─ url: https://dev.example\n│  ├─ name: dev\n│  ├─ description: n/a\n│  ├─ licenseModified: no\n│  ├─ licenseText: none\n│  └─ copyright: none\n├─ e@1.0.0\n│  ├─ licenses: GPL-2.0*\n│  ├─ name: e\n│  ├─ description: n/a\n│  ├─ licenseModified: no\n│  ├─ licenseText: none\n│  └─ copyright: none\n├─ extra@1.0.0\n│  ├─ licenses: BSD-2-Clause\n│  ├─ name: extra\n│  ├─ description: n/a\n│  ├─ licenseModified: no\n│  ├─ licenseText: none\n│  └─ copyright: none\n├─ f@1.0.0\n│  ├─ licenses: UNLICENSED\n│  ├─ private: true\n│  ├─ name: f\n│  ├─ description: n/a\n│  ├─ licenseModified: no\n│  ├─ licenseText: none\n│  └─ copyright: none\n├─ g@1.0.0\n│  ├─ licenses: MIT*\n│  ├─ name: g\n│  ├─ description: A report uses MIT terms.\n│  ├─ licenseModified: no\n│  ├─ licenseText: ISC\n│  ├─ copyright: none\n│  └─ licenseFile: node_modules/g/LICENSE\n├─ h@1.0.0\n│  ├─ licenses: Custom: https://example.org/terms\n│  ├─ name: h\n│  ├─ description: n/a\n│  ├─ licenseModified: no\n│  ├─ licenseText: none\n│  └─ copyright: none\n└─ i@1.0.0\n   ├─ licenses: UNKNOWN\n   ├─ name: i\n   ├─ description: n/a\n   ├─ licenseModified: no\n   ├─ licenseText: none\n   └─ copyright: none\n"
const specSummary = "├─ ISC: 2\n├─ BSD-3-Clause,MIT: 1\n├─ Public Domain: 1\n├─ Apache*: 1\n├─ MIT OR ISC: 1\n├─ GPL-2.0*: 1\n├─ BSD-2-Clause: 1\n├─ UNLICENSED: 1\n├─ MIT*: 1\n├─ Custom: https://example.org/terms: 1\n└─ UNKNOWN: 1\n"

func TestReportExecutable(t *testing.T) {
	root := makeRealisticFixture(t)
	layout := filepath.Join(filepath.Dir(root), "layout.json")
	binary := filepath.Join(t.TempDir(), "license-checker")
	if output, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %s %v", output, err)
	}
	run := func(args ...string) (string, string, error) {
		cmd := exec.Command(binary, args...)
		cmd.Dir = root
		cmd.Env = []string{"HOME=" + root, "PATH=" + os.Getenv("PATH")}
		var out, errout bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &errout
		err := cmd.Run()
		return out.String(), errout.String(), err
	}
	base := []string{"--start", root, "--no-color", "--relativeLicensePath", "--customPath", layout}
	for _, tc := range []struct{ name, flag, want string }{{"json", "--json", specJSON}, {"csv", "--csv", specCSV}, {"markdown", "--markdown", specMarkdown}, {"tree", "", specTree}, {"summary", "--summary", specSummary}} {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{}, base...)
			if tc.flag != "" {
				args = append(args, tc.flag)
			}
			out, errout, err := run(args...)
			if err != nil || out != tc.want+"\n" || errout != "" {
				t.Fatalf("error=%v stderr=%q stdout=%q", err, errout, out)
			}
		})
	}
	dir := t.TempDir()
	copies := filepath.Join(dir, "copies")
	outpath := filepath.Join(dir, "report")
	args := append(append([]string{}, base...), "--files", copies, "--out", outpath)
	out, errout, err := run(args...)
	want := ""
	for _, k := range []string{"@team/a@1.0.0", "b@1.0.0", "c@1.0.0", "desk@1.0.0", "dev@1.0.0", "e@1.0.0", "extra@1.0.0", "f@1.0.0", "h@1.0.0", "i@1.0.0"} {
		want += "no license file found for: " + k + "\n"
	}
	if err != nil || out != "" || errout != want {
		t.Fatalf("copy %q %q %v", out, errout, err)
	}
	if _, err = os.Stat(outpath); !os.IsNotExist(err) {
		t.Fatal("report exists", err)
	}
	for _, p := range []struct{ name, want string }{{"d@1.0.0-LICENSE.txt", "Copyright D\r\nSecond line\r\n\r\nCopyright D\r\nSecond line\r\n\r\nCopyright Other\r\n\r\nApache License \"notice\"\r\n"}, {"g@1.0.0-LICENSE.txt", "ISC\n"}} {
		b, e := os.ReadFile(filepath.Join(copies, p.name))
		if e != nil || string(b) != p.want {
			t.Fatalf("copy %s %q %v", p.name, b, e)
		}
	}
	bad := filepath.Join(dir, "bad.json")
	if e := os.WriteFile(bad, []byte(`{"name":"none","description":"n/a","licenseModified":"no","path":false,"licenseText":"none","copyright":"none","hasOwnProperty":"value"}`), 0600); e != nil {
		t.Fatal(e)
	}
	badcopies := filepath.Join(dir, "badcopies")
	badreport := filepath.Join(dir, "badreport")
	out, errout, err = run("--start", root, "--no-color", "--relativeLicensePath", "--customPath", bad, "--files", badcopies, "--out", badreport)
	if err == nil || out != "" || errout != "TypeError: obj.hasOwnProperty is not a function\n" {
		t.Fatalf("bad layout %q %q %v", out, errout, err)
	}
	for _, p := range []string{badcopies, badreport} {
		if _, e := os.Stat(p); !os.IsNotExist(e) {
			t.Fatal(p, e)
		}
	}
	occupied := filepath.Join(dir, "occupied")
	if e := os.WriteFile(occupied, nil, 0600); e != nil {
		t.Fatal(e)
	}
	out, errout, err = run(append(append([]string{}, base...), "--markdown", "--out", filepath.Join(occupied, "report"))...)
	if err == nil || out != "" || errout != "Error: EEXIST: file already exists, mkdir '"+occupied+"'\n" {
		t.Fatalf("occupied %q %q %v", out, errout, err)
	}
}

func TestReportExecutableEmptyAndDirectory(t *testing.T) {
	root := makeRealisticFixture(t)
	bin := filepath.Join(t.TempDir(), "license-checker")
	if b, e := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); e != nil {
		t.Fatalf("%s %v", b, e)
	}
	dir := t.TempDir()
	layout := filepath.Join(dir, "dir-layout.json")
	content := `{"name":"none","description":"n/a","licenseModified":"no","path":false,"licenseText":"none","copyright":"none","licenseFile":` + strconv.Quote(dir) + `}`
	if e := os.WriteFile(layout, []byte(content), 0600); e != nil {
		t.Fatal(e)
	}
	copies := filepath.Join(dir, "copies")
	cmd := exec.Command(bin, "--start", root, "--no-color", "--json", "--relativeLicensePath", "--customPath", layout, "--files", copies)
	cmd.Dir = root
	var out, errout bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errout
	e := cmd.Run()
	if exit, ok := e.(*exec.ExitError); !ok || exit.ExitCode() != 1 || out.Len() != 0 || errout.String() != "Error: EISDIR: illegal operation on a directory, read\n" {
		t.Fatalf("%v %q %q", e, out.String(), errout.String())
	}
	entries, e := os.ReadDir(copies)
	if e != nil || len(entries) != 0 {
		t.Fatal(entries, e)
	}
	empty := t.TempDir()
	out.Reset()
	errout.Reset()
	cmd = exec.Command(bin, "--start", empty, "--no-color", "--json")
	cmd.Dir = empty
	cmd.Stdout = &out
	cmd.Stderr = &errout
	e = cmd.Run()
	if e != nil || out.String() != "{}\n\n" || errout.String() != "Found error\nError: No packages found in this path..\n" {
		t.Fatalf("%v %q %q", e, out.String(), errout.String())
	}
}

func TestReportExecutableDefaultExit(t *testing.T) {
	root := makeRealisticFixture(t)
	bin := filepath.Join(t.TempDir(), "license-checker")
	if b, e := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); e != nil {
		t.Fatalf("%s %v", b, e)
	}
	cmd := exec.Command(bin)
	cmd.Dir = root
	cmd.Env = []string{"HOME=" + root, "PATH=" + os.Getenv("PATH")}
	if e := cmd.Run(); e != nil {
		t.Fatal(e)
	}
}
