package integration

import (
	"bytes"
	"context"
	"testing"
	"theseus.local/licensechecker/internal/deliver"
	"theseus.local/licensechecker/internal/derive"
	"theseus.local/licensechecker/internal/fileio"
	"theseus.local/licensechecker/internal/orderedjson"
	"theseus.local/licensechecker/internal/policy"
	"theseus.local/licensechecker/internal/render"
	"theseus.local/licensechecker/internal/scan"
	"theseus.local/licensechecker/internal/spdxcompat"
	"theseus.local/licensechecker/model"
)

func TestSelectionProducing35ModeCells(t *testing.T) {
	root, m := loadFixtureManifest(t)
	rows, cells := 0, 0
	for _, c := range m.Cases {
		if c.SelectionInputRecords == "" {
			continue
		}
		rows++
		t.Run(c.ID, func(t *testing.T) {
			load := func(name string) model.Value {
				t.Helper()
				v, err := orderedjson.DecodeJSON(readFixture(t, root, name))
				if err != nil {
					t.Fatal(err)
				}
				return v
			}
			o := load(c.Options).Object()
			input := load(c.SelectionInputRecords).Object()
			s := policy.New(spdxcompat.New(spdxcompat.BaselineData()), nil)
			prepared, err := s.PrepareExclude(o.Get("exclude"))
			if err != nil {
				t.Fatal(err)
			}
			d := derive.New(nil, nil, nil, nil)
			selected := model.NewObject()
			for _, k := range scan.SortedKeys(input) {
				r := input.Get(k).Object()
				if err := d.NormalizeRecord(r, o.Get("unknown"), o.Get("color")); err != nil {
					t.Fatal(err)
				}
				keep, err := s.KeepUnknown(r, o.Get("onlyunknown"))
				if err != nil {
					t.Fatal(err)
				}
				if keep {
					selected.Set(k, input.Get(k))
				}
			}
			records, err := s.ApplyRestrictions(selected, prepared, policy.OptionsFrom(o))
			if err != nil {
				t.Fatal(err)
			}
			got, err := render.EncodeJSON(model.ObjectValue(records), "  ")
			if err != nil || !bytes.Equal([]byte(got+"\n"), readFixture(t, root, c.InputRecords)) {
				t.Fatalf("actual produced map %s: %v", got, err)
			}
			for _, mode := range []string{"tree", "json", "csv", "markdown", "summary"} {
				cells++
				opt := render.RenderOptions{}
				switch mode {
				case "json":
					opt.JSON = model.Bool(true)
				case "csv":
					opt.CSV = model.Bool(true)
				case "markdown":
					opt.Markdown = model.Bool(true)
				case "summary":
					opt.Summary = model.Bool(true)
				}
				text, err := render.New(nil).Format(records, opt)
				if err != nil || !bytes.Equal([]byte(text), verifiedFixture(t, root, c.Files[mode+".report"])) {
					t.Fatalf("%s report %q: %v", mode, text, err)
				}
				var stdout bytes.Buffer
				w := deliver.New(fileio.OS{CWD: t.TempDir()}, &stdout, nil, t.TempDir())
				if err := w.Deliver(context.Background(), text, records, deliver.DeliveryOptions{}); err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(stdout.Bytes(), verifiedFixture(t, root, c.Files[mode+".stdout"])) || len(verifiedFixture(t, root, c.Files[mode+".stderr"])) != 0 {
					t.Fatal("stream bytes", mode)
				}
			}
		})
	}
	if rows != 7 || cells != 35 {
		t.Fatalf("selection rows/cells %d/%d", rows, cells)
	}
}
