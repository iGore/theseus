// Package diagnostic formats synchronous diagnostics; callers own stage timing
// and status decisions. It never exits the process or converts callback errors.
package diagnostic

import "theseus.local/licensechecker/model"

// EventKind names a fixed application-authored diagnostic.
type EventKind string

const (
	PolicyConflict EventKind = "policy-conflict"
	CommaWarning   EventKind = "comma-warning"
	FailOn         EventKind = "failOn"
	OnlyAllow      EventKind = "onlyAllow"
	MissingExport  EventKind = "missing-export"
	CallbackError  EventKind = "callback-error"
)

// Event retains original values until the sink applies JS string coercion.
type Event struct {
	Kind              EventKind
	Flag              string
	Package, Licenses model.Value
	Err               error
}

func fixed(e Event) (string, error) {
	coerce := func(v model.Value) (string, error) { return model.ToString(v) }
	switch e.Kind {
	case PolicyConflict:
		return "--failOn and --onlyAllow can not be used at the same time. Choose one or the other.", nil
	case CommaWarning:
		if e.Flag != "failOn" && e.Flag != "onlyAllow" {
			break
		}
		return "Warning: As of v17 the --" + e.Flag + " argument takes semicolons as delimeters instead of commas (some license names can contain commas)", nil
	case FailOn:
		s, err := coerce(e.Licenses)
		return "Found license defined by the --failOn flag: \"" + s + "\". Exiting.", err
	case OnlyAllow:
		p, err := coerce(e.Package)
		if err != nil {
			return "", err
		}
		s, err := coerce(e.Licenses)
		return "Package \"" + p + "\" is licensed under \"" + s + "\" which is not permitted by the --onlyAllow flag. Exiting.", err
	case MissingExport:
		p, err := coerce(e.Package)
		return "no license file found for: " + p, err
	}
	return "", &model.Fault{Kind: "Type", Stage: "diagnostic", Operation: "Emit", Message: "unknown diagnostic event or flag"}
}
