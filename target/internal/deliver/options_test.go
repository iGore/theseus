package deliver

import (
	"testing"
	"theseus.local/licensechecker/model"
)

func TestDeliveryOptionsCarrier(t *testing.T) {
	var zero DeliveryOptions
	if zero.Files.Kind() != model.UndefinedKind || zero.Out.Kind() != model.UndefinedKind {
		t.Fatal("zero must remain undefined")
	}
	for _, v := range []model.Value{model.Null(), model.Bool(false), model.String("path")} {
		o := DeliveryOptions{Files: v, Out: v}
		if !model.StrictEqual(o.Files, v) || !model.StrictEqual(o.Out, v) {
			t.Fatal("carrier altered value")
		}
	}
}
