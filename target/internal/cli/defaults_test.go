package cli

import (
	"math"
	"reflect"
	"testing"
	j "theseus/license-checker/internal/jsvalue"
)

func TestDefaults(t *testing.T) {
	for _, flag := range []string{"json", "markdown", "csv", "summary", ""} {
		o := j.NewObject()
		if flag != "" {
			o.Set(flag, j.Bool(true))
		}
		r := Defaults(o, "/audit/desk", j.Bool(true))
		c, _ := r.Get("color")
		if c.Boolean != (flag == "summary" || flag == "") {
			t.Fatal(flag, c)
		}
		s, _ := r.Get("start")
		d, _ := r.Get("direct")
		if s.Text != "/audit/desk" || !math.IsInf(d.Number, 1) {
			t.Fatal(s, d)
		}
	}
	o := j.NewObject()
	o.Set("json", j.Bool(true))
	o.Set("direct", j.Bool(true))
	r := Defaults(o, "/audit/desk", j.Bool(true))
	if !reflect.DeepEqual(r.Keys(), []string{"json", "direct", "color", "start", "relativeLicensePath"}) {
		t.Fatal(r.Keys())
	}
	d, _ := r.Get("direct")
	if d.Number != 0 {
		t.Fatal(d)
	}
}
func TestOptionAccessors(t *testing.T) {
	o := j.NewObject()
	o.Set("start", j.String("/audit"))
	o.Set("direct", j.Number(math.Inf(1)))
	o.Set("json", j.Bool(true))
	if Start(o) != "/audit" || !JSON(o) || !math.IsInf(Direct(o), 1) {
		t.Fatal("wrong accessors")
	}
}

func TestOptionAccessor(t *testing.T) {
	o := j.NewObject()
	o.Set("x", j.Bool(true))
	v := option(o, "x")
	if v.Kind != j.BooleanKind || !v.Boolean {
		t.Fatalf("option(x) = %#v", v)
	}
	if v := option(o, "missing"); v.Kind != j.UndefinedKind {
		t.Fatalf("missing = %#v", v)
	}
}

func TestOptionStringAccessor(t *testing.T) {
	o := j.NewObject()
	o.Set("x", j.String("v"))
	if got := optionString(o, "x"); got != "v" {
		t.Fatalf("optionString = %q", got)
	}
}

func TestStartAccessor(t *testing.T) {
	o := j.NewObject()
	o.Set("start", j.String("/audit/desk"))
	if got := Start(o); got != "/audit/desk" {
		t.Fatalf("Start = %q", got)
	}
}

func TestJSONAccessor(t *testing.T) {
	o := j.NewObject()
	o.Set("json", j.Bool(true))
	if !JSON(o) {
		t.Fatal("JSON = false")
	}
	o.Set("json", j.Bool(false))
	if JSON(o) {
		t.Fatal("JSON = true")
	}
}

func TestCSVAccessor(t *testing.T) {
	o := j.NewObject()
	o.Set("csv", j.Bool(true))
	if !CSV(o) {
		t.Fatal("CSV = false")
	}
	o.Set("csv", j.Bool(false))
	if CSV(o) {
		t.Fatal("CSV = true")
	}
}

func TestMarkdownAccessor(t *testing.T) {
	o := j.NewObject()
	o.Set("markdown", j.Bool(true))
	if !Markdown(o) {
		t.Fatal("Markdown = false")
	}
	o.Set("markdown", j.Bool(false))
	if Markdown(o) {
		t.Fatal("Markdown = true")
	}
}

func TestSummaryAccessor(t *testing.T) {
	o := j.NewObject()
	o.Set("summary", j.Bool(true))
	if !Summary(o) {
		t.Fatal("Summary = false")
	}
	o.Set("summary", j.Bool(false))
	if Summary(o) {
		t.Fatal("Summary = true")
	}
}

func TestProductionAccessor(t *testing.T) {
	o := j.NewObject()
	o.Set("production", j.Bool(true))
	if !Production(o) {
		t.Fatal("Production = false")
	}
	o.Set("production", j.Bool(false))
	if Production(o) {
		t.Fatal("Production = true")
	}
}

func TestDevelopmentAccessor(t *testing.T) {
	o := j.NewObject()
	o.Set("development", j.Bool(true))
	if !Development(o) {
		t.Fatal("Development = false")
	}
	o.Set("development", j.Bool(false))
	if Development(o) {
		t.Fatal("Development = true")
	}
}

func TestUnknownOptionAccessor(t *testing.T) {
	o := j.NewObject()
	o.Set("unknown", j.Bool(true))
	if !UnknownOption(o) {
		t.Fatal("UnknownOption = false")
	}
	o.Set("unknown", j.Bool(false))
	if UnknownOption(o) {
		t.Fatal("UnknownOption = true")
	}
}

func TestOnlyUnknownAccessor(t *testing.T) {
	o := j.NewObject()
	o.Set("onlyunknown", j.Bool(true))
	if !OnlyUnknown(o) {
		t.Fatal("OnlyUnknown = false")
	}
	o.Set("onlyunknown", j.Bool(false))
	if OnlyUnknown(o) {
		t.Fatal("OnlyUnknown = true")
	}
}

func TestRelativeLicensePathAccessor(t *testing.T) {
	o := j.NewObject()
	o.Set("relativeLicensePath", j.Bool(true))
	if !RelativeLicensePath(o) {
		t.Fatal("RelativeLicensePath = false")
	}
	o.Set("relativeLicensePath", j.Bool(false))
	if RelativeLicensePath(o) {
		t.Fatal("RelativeLicensePath = true")
	}
}

func TestExcludePrivatePackagesAccessor(t *testing.T) {
	o := j.NewObject()
	o.Set("excludePrivatePackages", j.Bool(true))
	if !ExcludePrivatePackages(o) {
		t.Fatal("ExcludePrivatePackages = false")
	}
	o.Set("excludePrivatePackages", j.Bool(false))
	if ExcludePrivatePackages(o) {
		t.Fatal("ExcludePrivatePackages = true")
	}
}

func TestDirectAccessor(t *testing.T) {
	o := j.NewObject()
	o.Set("direct", j.Number(0))
	if got := Direct(o); got != 0 {
		t.Fatalf("Direct = %v", got)
	}
	o.Set("direct", j.Number(math.Inf(1)))
	if !math.IsInf(Direct(o), 1) {
		t.Fatal("Direct is not unlimited")
	}
}

func TestColorAccessor(t *testing.T) {
	o := j.NewObject()
	o.Set("color", j.Bool(false))
	got := Color(o)
	if got.Kind != j.BooleanKind || got.Boolean {
		t.Fatalf("Color = %#v", got)
	}
}

func TestCustomFormatAccessor(t *testing.T) {
	o := j.NewObject()
	o.Set("customFormat", j.String("x"))
	got := CustomFormat(o)
	if got.Kind != j.StringKind || got.Text != "x" {
		t.Fatalf("CustomFormat = %#v", got)
	}
}

func TestCustomPathAccessor(t *testing.T) {
	o := j.NewObject()
	o.Set("customPath", j.String("/a"))
	got := CustomPath(o)
	if got.Kind != j.StringKind || got.Text != "/a" {
		t.Fatalf("CustomPath = %#v", got)
	}
	missing := CustomPath(j.NewObject())
	if missing.Kind != j.UndefinedKind {
		t.Fatalf("CustomPath missing = %#v", missing)
	}
}

func TestOutAccessor(t *testing.T) {
	o := j.NewObject()
	o.Set("out", j.String("/a"))
	got := Out(o)
	if got.Kind != j.StringKind || got.Text != "/a" {
		t.Fatalf("Out = %#v", got)
	}
	missing := Out(j.NewObject())
	if missing.Kind != j.UndefinedKind {
		t.Fatalf("Out missing = %#v", missing)
	}
}

func TestFilesAccessor(t *testing.T) {
	o := j.NewObject()
	o.Set("files", j.String("/a"))
	got := Files(o)
	if got.Kind != j.StringKind || got.Text != "/a" {
		t.Fatalf("Files = %#v", got)
	}
	missing := Files(j.NewObject())
	if missing.Kind != j.UndefinedKind {
		t.Fatalf("Files missing = %#v", missing)
	}
}

func TestExcludeAccessor(t *testing.T) {
	o := j.NewObject()
	o.Set("exclude", j.String("MIT"))
	got := Exclude(o)
	if got.Kind != j.StringKind || got.Text != "MIT" {
		t.Fatalf("Exclude = %#v", got)
	}
	missing := Exclude(j.NewObject())
	if missing.Kind != j.UndefinedKind {
		t.Fatalf("Exclude missing = %#v", missing)
	}
}

func TestFailOnAccessor(t *testing.T) {
	o := j.NewObject()
	o.Set("failOn", j.String("MIT"))
	got := FailOn(o)
	if got.Kind != j.StringKind || got.Text != "MIT" {
		t.Fatalf("FailOn = %#v", got)
	}
	missing := FailOn(j.NewObject())
	if missing.Kind != j.UndefinedKind {
		t.Fatalf("FailOn missing = %#v", missing)
	}
}

func TestOnlyAllowAccessor(t *testing.T) {
	o := j.NewObject()
	o.Set("onlyAllow", j.String("ISC"))
	got := OnlyAllow(o)
	if got.Kind != j.StringKind || got.Text != "ISC" {
		t.Fatalf("OnlyAllow = %#v", got)
	}
	missing := OnlyAllow(j.NewObject())
	if missing.Kind != j.UndefinedKind {
		t.Fatalf("OnlyAllow missing = %#v", missing)
	}
}

func TestPackagesAccessor(t *testing.T) {
	o := j.NewObject()
	o.Set("packages", j.String("a@1"))
	got := Packages(o)
	if got.Kind != j.StringKind || got.Text != "a@1" {
		t.Fatalf("Packages = %#v", got)
	}
	missing := Packages(j.NewObject())
	if missing.Kind != j.UndefinedKind {
		t.Fatalf("Packages missing = %#v", missing)
	}
}

func TestExcludePackagesAccessor(t *testing.T) {
	o := j.NewObject()
	o.Set("excludePackages", j.String("b@1"))
	got := ExcludePackages(o)
	if got.Kind != j.StringKind || got.Text != "b@1" {
		t.Fatalf("ExcludePackages = %#v", got)
	}
	missing := ExcludePackages(j.NewObject())
	if missing.Kind != j.UndefinedKind {
		t.Fatalf("ExcludePackages missing = %#v", missing)
	}
}
func TestCSVComponentPrefixAccessor(t *testing.T) {
	o := j.NewObject()
	o.Set("csvComponentPrefix", j.String("p"))
	v := CSVComponentPrefix(o)
	if v.Kind != j.StringKind || v.Text != "p" {
		t.Fatal(v)
	}
	if CSVComponentPrefix(j.NewObject()).Kind != j.UndefinedKind {
		t.Fatal("missing prefix")
	}
}
