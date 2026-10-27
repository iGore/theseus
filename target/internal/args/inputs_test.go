package args

import (
	"math"
	"reflect"
	"testing"

	"theseus.local/licensechecker/internal/policy"
	"theseus.local/licensechecker/model"
)

func TestInputsAllSchemaAndIdentity(t *testing.T) {
	o := model.NewObject()
	for _, option := range New(Context{}).Known() {
		o.Set(option.Name, model.String(option.Name))
	}
	format := model.ObjectValue(model.NewObject())
	o.Set("customFormat", format)
	o.Set("direct", model.Number(math.Inf(1)))
	o.Set("extra", model.ArrayValue(model.NewArray(model.Null())))
	keys := o.Keys()
	in := Inputs(model.ParseOptions{Values: o})
	if in.Options.Values != o || in.Scan.Values != o || !reflect.DeepEqual(keys, o.Keys()) {
		t.Fatal("projection copied or mutated full bag")
	}
	for _, key := range keys {
		if !model.StrictEqual(in.Scan.Values.Get(key), o.Get(key)) {
			t.Fatalf("lost %s", key)
		}
	}
	views := map[string]model.Value{
		"help": in.Help, "version": in.Version, "json": in.Render.JSON,
		"csv": in.Render.CSV, "markdown": in.Render.Markdown, "summary": in.Render.Summary,
		"color": in.Render.Color, "out": in.Render.Out, "customFormat": in.Render.CustomFormat,
		"csvComponentPrefix": in.Render.CSVComponentPrefix, "files": in.Delivery.Files,
	}
	for key, got := range views {
		if !model.StrictEqual(got, o.Get(key)) {
			t.Errorf("view %s changed value", key)
		}
	}
	if !model.StrictEqual(in.Delivery.Out, in.Render.Out) {
		t.Fatal("files must not suppress out")
	}
	// Scan may replace customFormat after loading customPath. The original bag is
	// shared; the pre-scan render view deliberately is a snapshot, not a pointer.
	effective := model.ArrayValue(model.NewArray(model.String("effective")))
	in.Scan.Values.Set("customFormat", effective)
	if !model.StrictEqual(in.Options.Values.Get("customFormat"), effective) || !model.StrictEqual(in.Render.CustomFormat, format) {
		t.Fatal("original/effective customFormat seam")
	}
	in.Render.CustomFormat = effective // F-001 refreshes from ScanResult.CustomFormat.
	if !model.StrictEqual(in.Render.CustomFormat, effective) {
		t.Fatal("effective format refresh")
	}
}

func TestParsedInputsConsumerSeams(t *testing.T) {
	p := New(Context{CWD: "/work"})
	parsed, err := p.Parse([]string{"node", "tool", "--json", "--csv", "--markdown", "--production", "--development", "--failOn", "MIT; ISC", "--onlyAllow", "Apache-2.0", "--packages", "a@1; b@2", "--excludePackages", "c@3", "--excludePrivatePackages", "--onlyunknown", "--exclude", "BSD"})
	if err != nil {
		t.Fatal(err)
	}
	in := Inputs(parsed)
	for _, v := range []model.Value{in.Render.JSON, in.Render.CSV, in.Render.Markdown, in.Scan.Values.Get("production"), in.Scan.Values.Get("development")} {
		if !model.StrictEqual(v, model.Bool(true)) {
			t.Fatal("simultaneous flags lost")
		}
	}
	opts := policy.OptionsFrom(in.Scan.Values)
	for key, got := range map[string]model.Value{
		"onlyunknown": opts.OnlyUnknown, "exclude": opts.Exclude,
		"packages": opts.Packages, "excludePackages": opts.ExcludePackages,
		"excludePrivatePackages": opts.ExcludePrivatePackages,
		"failOn":                 opts.FailOn, "onlyAllow": opts.OnlyAllow,
	} {
		if !model.StrictEqual(got, parsed.Values.Get(key)) {
			t.Fatalf("policy %s changed", key)
		}
	}
	if opts.FailOn.String() != "MIT; ISC" || opts.Packages.String() != "a@1; b@2" {
		t.Fatal("policy prematurely split/trimmed")
	}
	if !math.IsInf(in.Scan.Values.Get("direct").Number(), 1) || in.Scan.Values.Get("direct").Kind() != model.NumberKind {
		t.Fatal("depth no longer Value Infinity")
	}
}

func TestInputsMissingAndExplicitValues(t *testing.T) {
	for _, o := range []*model.Object{nil, model.NewObject()} {
		in := Inputs(model.ParseOptions{Values: o})
		if in.Options.Values != o || in.Scan.Values != o {
			t.Fatal("empty bag allocated/defaulted")
		}
		for _, v := range []model.Value{in.Help, in.Version, in.Render.JSON, in.Render.CSV, in.Render.Markdown, in.Render.Summary, in.Render.Color, in.Render.Out, in.Render.CustomFormat, in.Render.CSVComponentPrefix, in.Delivery.Files, in.Delivery.Out} {
			if v.Kind() != model.UndefinedKind {
				t.Fatal("missing field defaulted")
			}
		}
	}
	for _, v := range []model.Value{model.Undefined(), model.Null(), model.Bool(false), model.Number(0), model.String(""), model.FunctionValue(model.NewFunction("f", "f"))} {
		o := model.NewObject()
		for _, key := range []string{"help", "version", "json", "csv", "markdown", "production", "development", "customFormat"} {
			o.Set(key, v)
		}
		in := Inputs(model.ParseOptions{Values: o})
		if !model.StrictEqual(in.Help, v) || !model.StrictEqual(in.Render.CustomFormat, v) || !model.StrictEqual(in.Render.CSV, v) {
			t.Fatal("typed value coerced")
		}
		for _, key := range o.Keys() {
			if _, present := in.Scan.Values.Lookup(key); !present {
				t.Fatalf("lost presence %s", key)
			}
		}
	}
}
