package diagnostic

import (
	"io"
	"sync"
	"theseus.local/licensechecker/model"
	"time"
)

// Styler is the minimal shared style support view used by ConfigFrom.
type Styler interface{ Support() model.Value }

// Config contains an invocation snapshot, never ambient process state.
type Config struct {
	Environment model.Environment
	Styler      Styler
}

// ConfigFrom snapshots environment before any logger is constructed.
func ConfigFrom(env model.Environment, styler Styler) Config {
	return Config{Environment: env.Snapshot(), Styler: styler}
}

// Logger synchronously routes fixed diagnostics to stderr and debug logs to
// stdout. Presentation and elapsed state are invocation-local and synchronized.
type Logger struct {
	mu      sync.Mutex
	env     model.Environment
	options map[string]model.Value
	last    map[string]time.Time
}

// New copies configuration again so Config can safely be reused by callers.
func New(c Config) *Logger {
	e := c.Environment.Snapshot()
	if e.Clock == nil {
		e.Clock = time.Now
	}
	return &Logger{env: e, options: parseOptions(e.Env), last: make(map[string]time.Time)}
}

func (l *Logger) write(w io.Writer, stream, s string) error {
	if w == nil {
		return &model.Fault{Kind: "IO", Stage: "diagnostic", Operation: "write", Path: stream, Message: "diagnostic stream is unavailable"}
	}
	n, err := io.WriteString(w, s)
	if err == nil && n != len(s) {
		err = io.ErrShortWrite
	}
	if err != nil {
		return &model.Fault{Kind: "IO", Stage: "diagnostic", Operation: "write", Path: stream, Cause: err}
	}
	return nil
}

// Emit formats one event. CallbackError emits its fixed prefix before detail.
// Any failed write stops immediately without retry or recursive diagnostics.
func (l *Logger) Emit(e Event) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if e.Kind == CallbackError {
		if e.Err == nil {
			return nil
		}
		if err := l.write(l.env.Stderr, "stderr", "Found error\n"); err != nil {
			return err
		}
		return l.write(l.env.Stderr, "stderr", inspectError(e.Err, defaultInspection())+"\n")
	}
	s, err := fixed(e)
	if err != nil {
		return err
	}
	return l.write(l.env.Stderr, "stderr", s+"\n")
}

// InspectError prints compatible fatal detail without a callback prefix.
// Emitted policy exits must be handled by the caller, not reprinted here.
func (l *Logger) InspectError(err error) error {
	if err == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.write(l.env.Stderr, "stderr", inspectError(err, defaultInspection())+"\n")
}

// InspectionOptions returns an independent copy, including generic DEBUG_* keys.
func (l *Logger) InspectionOptions() map[string]model.Value {
	l.mu.Lock()
	defer l.mu.Unlock()
	m := make(map[string]model.Value, len(l.options))
	for k, v := range l.options {
		m[k] = v
	}
	return m
}
