// Package style implements the application-used chalk 2.4.1 rules with injected
// support. It never changes process-global state or strips existing ANSI.
package style

import (
	"strings"
	"theseus.local/licensechecker/model"
)

// Profile keeps global enablement and support level distinct from parsed Color.
// Platform/Term select chalk's simple-Windows blue/dim compatibility branch.
type Profile struct {
	Enabled        bool
	Level          int
	Platform, Term string
}

// Styler is immutable and safe for sharing across one invocation's consumers.
type Styler struct{ p Profile }

// New binds the selected profile without observing ambient state.
func New(p Profile) *Styler { return &Styler{p} }

// Enabled returns the global enabled switch, independently of parsed color.
func (s *Styler) Enabled() bool { return s.p.Enabled }

// Level returns the selected global level.
func (s *Styler) Level() int { return s.p.Level }

// Support returns false or the ordered supports-color capability object.
func (s *Styler) Support() model.Value {
	if s.p.Level <= 0 {
		return model.Bool(false)
	}
	o := model.NewObject()
	o.Set("level", model.Number(float64(s.p.Level)))
	o.Set("hasBasic", model.Bool(true))
	o.Set("has256", model.Bool(s.p.Level >= 2))
	o.Set("has16m", model.Bool(s.p.Level >= 3))
	return model.ObjectValue(o)
}

// Blue colors a name segment (empty strings receive no escape codes).
func (s *Styler) Blue(v string) string { return s.Apply([]string{"blue"}, v) }

// Dim styles a separator.
func (s *Styler) Dim(v string) string { return s.Apply([]string{"dim"}, v) }

// Green colors a version segment.
func (s *Styler) Green(v string) string { return s.Apply([]string{"green"}, v) }

// BoldRed styles derivation sentinels without consulting parsed color.
func (s *Styler) BoldRed(v string) string { return s.Apply([]string{"bold", "red"}, v) }

// Apply composes application-used styles and their overlapping reset groups.
// Arguments follow chalk's space-separated multiargument behavior.
func (s *Styler) Apply(styles []string, args ...string) string {
	str := strings.Join(args, " ")
	if !s.p.Enabled || s.p.Level <= 0 || str == "" {
		return str
	}
	simple := s.p.Platform == "win32" && !strings.HasPrefix(strings.ToLower(s.p.Term), "xterm")
	grey := false
	for _, k := range styles {
		grey = grey || k == "gray" || k == "grey"
	}
	for i := len(styles) - 1; i >= 0; i-- {
		open, close := "", ""
		switch styles[i] {
		case "blue":
			open = "\x1b[34m"
			if simple {
				open = "\x1b[94m"
			}
			close = "\x1b[39m"
		case "green":
			open = "\x1b[32m"
			close = "\x1b[39m"
		case "red":
			open = "\x1b[31m"
			close = "\x1b[39m"
		case "gray", "grey":
			open = "\x1b[90m"
			close = "\x1b[39m"
		case "bold":
			open = "\x1b[1m"
			close = "\x1b[22m"
		case "dim":
			open = "\x1b[2m"
			if simple && grey {
				open = ""
			}
			close = "\x1b[22m"
		default:
			continue
		}
		str = open + strings.ReplaceAll(str, close, open) + close
		// JS /\r?\n/g: preserve CRLF exactly and close before, not inside it.
		var b strings.Builder
		for j := 0; j < len(str); j++ {
			if str[j] == '\r' && j+1 < len(str) && str[j+1] == '\n' {
				b.WriteString(close)
				b.WriteString("\r\n")
				b.WriteString(open)
				j++
			} else if str[j] == '\n' {
				b.WriteString(close)
				b.WriteByte('\n')
				b.WriteString(open)
			} else {
				b.WriteByte(str[j])
			}
		}
		str = b.String()
	}
	return str
}
