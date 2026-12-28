package termstyle

import "theseus/license-checker/internal/jsvalue"

type Stream struct {
	Level      int
	Enabled    bool
	Capability jsvalue.Value
}
type State struct{ Stdout, Stderr Stream }

func NewState(argv []string, env map[string]string, stdoutTTY, stderrTTY bool) State {
	out, err := Level(argv, env, stdoutTTY), Level(argv, env, stderrTTY)
	return State{Stream{out, out > 0, Capability(out)}, Stream{err, err > 0, Capability(err)}}
}
