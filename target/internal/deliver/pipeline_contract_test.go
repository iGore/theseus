package deliver

import (
	"context"
	"io"
	"testing"

	"theseus.local/licensechecker/internal/render"
	"theseus.local/licensechecker/model"
)

// This is the executable owner's integration contract, not CLI lifecycle proof:
// render the same object first, return immediately on error, then Deliver it.
func TestPipelineContractFiveModesFourDestinations(t *testing.T) {
	for _, mode := range []string{"tree", "summary", "json", "csv", "markdown"} {
		for _, files := range []bool{false, true} {
			for _, out := range []bool{false, true} {
				t.Run(mode+string(rune('0'+boolint(files)*2+boolint(out))), func(t *testing.T) {
					s := new(spyFS)
					w := New(s, io.Discard, new(sink), "/cwd")
					r := model.NewObject()
					ro := render.RenderOptions{JSON: model.Bool(mode == "json"), CSV: model.Bool(mode == "csv"), Markdown: model.Bool(mode == "markdown"), Summary: model.Bool(mode == "summary")}
					o := DeliveryOptions{}
					if files {
						o.Files = model.String("L")
					}
					if out {
						o.Out = model.String("report")
						ro.Out = o.Out
					}
					formatted, e := render.New(nil).Format(r, ro)
					if e != nil {
						t.Fatal(e)
					}
					if len(s.trace) != 0 {
						t.Fatal("delivery before render")
					}
					if e = w.Deliver(context.Background(), formatted, r, o); e != nil {
						t.Fatal(e)
					}
					wantOps := 0
					if files {
						wantOps = 1
					} else if out {
						wantOps = 2
					}
					if len(s.trace) != wantOps {
						t.Fatal(s.trace)
					}
				})
			}
		}
	}
	// A genuine renderer failure (circular JSON) must return before Deliver.
	for _, files := range []bool{false, true} {
		for _, out := range []bool{false, true} {
			s := new(spyFS)
			r := model.NewObject()
			r.Set("self", model.ObjectValue(r))
			o := DeliveryOptions{}
			if files {
				o.Files = model.String("L")
			}
			if out {
				o.Out = model.String("out")
			}
			formatted, e := render.New(nil).Format(r, render.RenderOptions{JSON: model.Bool(true)})
			if e == nil {
				e = New(s, io.Discard, new(sink), "/cwd").Deliver(context.Background(), formatted, r, o)
			}
			if e == nil || len(s.trace) != 0 {
				t.Fatal("render failure must precede side effects", e, s.trace)
			}
		}
	}
}
