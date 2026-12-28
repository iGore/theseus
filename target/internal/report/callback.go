package report

import (
	"fmt"
	"strings"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

// Callback combines diagnostic reporting, rendering and sink dispatch.
type Callback struct {
	Renderer Renderer
	Sink     Sink
	Options  Options
	Schema   jsvalue.Value
}

func (c Callback) Deliver(pending error, rows *records.Set) error {
	if pending != nil {
		fmt.Fprintln(c.Sink.Stderr, "Found error")
		message := pending.Error()
		if !strings.HasPrefix(message, "Error: ") && !strings.HasPrefix(message, "TypeError: ") {
			message = "Error: " + message
		}
		fmt.Fprintln(c.Sink.Stderr, message)
	}
	text, e := c.Renderer.Render(rows, c.Options, c.Schema)
	if e != nil {
		return e
	}
	return c.Sink.Emit(rows, text, c.Options)
}
