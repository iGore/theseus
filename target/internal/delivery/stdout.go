package delivery

import (
	"io"
	"theseus/license-checker/internal/diag"
)

func PresentCallbackError(w io.Writer, err error) {
	if err != nil {
		c := diag.NewConsole(io.Discard, w, diag.Profile{})
		c.Error("Found error")
		c.Error("Error: " + err.Error())
	}
}

func DeliverRoot(w io.Writer, report string) error {
	_, err := io.WriteString(w, report+"\n")
	return err
}
