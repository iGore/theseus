package scan

import (
	"testing"
	"theseus.local/licensechecker/internal/args"
	"theseus.local/licensechecker/model"
)

func TestCallableVersusDefaultsAndDevForwarding(t *testing.T) {
	parser := args.New(args.Context{CWD: "/snapshot"})
	for _, p := range []bool{false, true} {
		for _, d := range []bool{false, true} {
			o := model.NewObject()
			o.Set("start", model.String("./literal"))
			o.Set("direct", model.Bool(true))
			o.Set("production", model.Bool(p))
			o.Set("development", model.Bool(d))
			r := ResolverOptions(o, nil)
			if r.Start.String() != "./literal" || r.Depth.Kind() != model.BoolKind || r.Dev != (!p && !d) {
				t.Fatal(r)
			}
			parsed, err := parser.Defaults(o)
			if err != nil {
				t.Fatal(err)
			}
			r = ResolverOptions(parsed.Values, nil)
			if r.Depth.Kind() != model.NumberKind || r.Depth.Number() != 0 {
				t.Fatal(r)
			}
		}
	}
}
