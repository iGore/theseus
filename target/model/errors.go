package model

// ErrorData is configuration data, not a terminal result. Only Properties are
// enumerable; fault metadata stays outside the JavaScript property namespace.
type ErrorData struct {
	Message    string
	Properties *Object
	fault      *Fault
}

// ErrorValue constructs a truthy error value with a nonenumerable message.
func ErrorValue(message string) Value {
	return Value{kind: ErrorKind, errorValue: &ErrorData{Message: message, Properties: NewObject()}}
}

// ErrorValueFromFault retains category, operation, path and cause for inspection
// without converting the value into a terminal return or enumerable Go fields.
func ErrorValueFromFault(fault *Fault) Value {
	if fault == nil {
		return ErrorValue("")
	}
	v := ErrorValue(fault.Error())
	v.errorValue.fault = fault
	return v
}

// Error and Unwrap permit errors.Is/As inspection; ErrorData has no Terminal marker.
func (e *ErrorData) Error() string { return e.Message }
func (e *ErrorData) Unwrap() error {
	if e.fault == nil {
		return nil
	}
	return e.fault
}

// DiagnosticProperties exposes only explicitly assigned enumerable properties.
func (e *ErrorData) DiagnosticProperties() *Object { return e.Properties }

// Terminal marks a failure returned in the terminal (second) return channel.
// Resolver callback errors and configuration ErrorValue data are not converted
// to this channel simply because they contain error detail.
type Terminal interface {
	error
	Terminal()
}

// Fault retains the real operation and its cause across terminal stage returns.
// Kind is one of Type, Parse, IO, Cancelled or Policy. It is a string so callers
// can construct faults without coupling to a second value-kind enumeration.
type Fault struct {
	Kind, Stage, Operation, Path, Message string
	Cause                                 error
}

func (f *Fault) Error() string {
	if f.Message != "" {
		return f.Message
	}
	if f.Cause != nil {
		return f.Cause.Error()
	}
	return f.Kind + " error"
}
func (f *Fault) Unwrap() error { return f.Cause }
func (*Fault) Terminal()       {}

// PolicyExit represents an explicit stop, not a recoverable callback error.
// Producers set Code=1 and Emitted only after successful diagnostic emission.
// Consumers use errors.As through wrappers to avoid printing it twice.
type PolicyExit struct {
	Code    int
	Emitted bool
	Cause   error
}

func (*PolicyExit) Error() string   { return "policy termination" }
func (p *PolicyExit) Unwrap() error { return p.Cause }
func (*PolicyExit) Terminal()       {}
