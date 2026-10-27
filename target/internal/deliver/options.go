// Package deliver writes rendered reports and original license bytes.
package deliver

import "theseus.local/licensechecker/model"

// DeliveryOptions preserves raw destination values; Files takes priority over Out.
type DeliveryOptions struct {
	Files, Out model.Value
}
