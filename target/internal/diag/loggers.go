package diag

import (
	"fmt"
	"theseus/license-checker/internal/console"
	"theseus/license-checker/internal/jsvalue"

	"io"
	"regexp"
	"sort"
	"strconv"

	"strings"
	"sync"
	"time"
)

type Config struct {
	Env            map[string]string
	EnvOrder       []string
	Stdout, Stderr io.Writer
	PID            int
	StderrTTY      bool
	Clock          func() time.Time
}
type Loggers struct {
	config                                  Config
	AppEnabled, RDSEnabled, ResolverEnabled bool
	colors, hideDate                        bool
	previous                                time.Time
	mu                                      sync.Mutex
}

func nativeEnabled(env, name string) bool {
	for _, p := range strings.Split(env, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		re, e := regexp.Compile("(?i)^" + strings.ReplaceAll(regexp.QuoteMeta(p), `\*`, ".*") + "$")
		if e == nil && re.MatchString(name) {
			return true
		}
	}
	return false
}
func optionTrue(s string) bool {
	switch strings.ToLower(s) {
	case "yes", "on", "true", "enabled":
		return true
	case "no", "off", "false", "disabled", "null", "", "0":
		return false
	}
	n, err := strconv.ParseFloat(s, 64)
	return err == nil && n != 0
}
func NewLoggers(c Config) *Loggers {
	if c.Stdout == nil {
		c.Stdout = io.Discard
	}
	if c.Stderr == nil {
		c.Stderr = io.Discard
	}
	if c.Clock == nil {
		c.Clock = time.Now
	}
	l := &Loggers{config: c, AppEnabled: NamespaceEnabled(c.Env["DEBUG"], "license-checker:log"), RDSEnabled: nativeEnabled(c.Env["NODE_DEBUG"], "rds"), ResolverEnabled: nativeEnabled(c.Env["NODE_DEBUG"], "read-installed"), colors: c.StderrTTY}
	entries := append([]string(nil), c.EnvOrder...)
	if c.EnvOrder == nil {
		keys := make([]string, 0, len(c.Env))
		for k := range c.Env {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			entries = append(entries, k+"="+c.Env[k])
		}
	}
	for _, entry := range entries {
		k, v, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		switch strings.ToUpper(k) {
		case "DEBUG_COLORS":
			l.colors = optionTrue(v)
		case "DEBUG_HIDE_DATE":
			l.hideDate = optionTrue(v)
		}
	}
	return l
}
func (l *Loggers) app(msg string) {
	if !l.AppEnabled {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.config.Clock()
	if l.colors {
		h := int32(0)
		for _, c := range "license-checker:log" {
			h = (h << 5) - h + int32(c)
		}
		if h < 0 {
			h = -h
		}
		colors := []int{6, 2, 3, 4, 5, 1}
		code := colors[int(h)%len(colors)]
		prefix := fmt.Sprintf("  \x1b[3%d;1mlicense-checker:log \x1b[0m", code)
		diff := time.Duration(0)
		if !l.previous.IsZero() {
			diff = now.Sub(l.previous)
		}
		l.previous = now
		fmt.Fprintln(l.config.Stdout, prefix+strings.ReplaceAll(msg, "\n", "\n"+prefix)+fmt.Sprintf(" \x1b[3%dm+%s\x1b[0m", code, Elapsed(diff)))
		return
	}
	date := ""
	if !l.hideDate {
		date = now.UTC().Format("2006-01-02T15:04:05.000Z") + " "
	}
	fmt.Fprintln(l.config.Stdout, date+"license-checker:log "+msg)
}
func (l *Loggers) Scanning(path string) { l.app("scanning " + path) }
func (l *Loggers) Mismatch(path, name, version, found, actual string) {
	l.app(fmt.Sprintf("unmet dependency %s requires %s@'%s' but will load\n%s,\nwhich is version %s", path, name, version, found, actual))
}
func (l *Loggers) RawMismatch(message string) { l.app("unmet dependency " + message) }
func formatArgs(format string, args ...any) string {
	v := []jsvalue.Value{jsvalue.String(format)}
	for _, a := range args {
		switch x := a.(type) {
		case jsvalue.Value:
			v = append(v, x)
		case string:
			v = append(v, jsvalue.String(x))
		case int:
			v = append(v, jsvalue.Number(float64(x)))
		case []string:
			ar := make([]jsvalue.Value, len(x))
			for i, s := range x {
				ar[i] = jsvalue.String(s)
			}
			v = append(v, jsvalue.Array(ar))
		case nil:
			v = append(v, jsvalue.Null())
		default:
			v = append(v, jsvalue.String(fmt.Sprint(x)))
		}
	}
	return console.Format(v...)
}
func (l *Loggers) Resolver(format string, args ...any) {
	if l.ResolverEnabled {
		l.mu.Lock()
		defer l.mu.Unlock()
		fmt.Fprintf(l.config.Stderr, "READ-INSTALLED %d: %s\n", l.config.PID, formatArgs(format, args...))
	}
}
func (l *Loggers) ResolverValue(v jsvalue.Value) {
	if l.ResolverEnabled {
		l.mu.Lock()
		defer l.mu.Unlock()
		fmt.Fprintf(l.config.Stderr, "READ-INSTALLED %d: %s\n", l.config.PID, console.Format(v))
	}
}
func (l *Loggers) RDS(format string, args ...any) {
	if l.RDSEnabled {
		l.mu.Lock()
		defer l.mu.Unlock()
		fmt.Fprintf(l.config.Stderr, "RDS %d: %s\n", l.config.PID, formatArgs(format, args...))
	}
}

// Error emits the application error namespace after policy passes.
func (l *Loggers) Error(err error) {
	if err == nil || !NamespaceEnabled(l.config.Env["DEBUG"], "license-checker:error") {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	date := ""
	if !l.hideDate && !l.colors {
		date = l.config.Clock().UTC().Format("2006-01-02T15:04:05.000Z") + " "
	}
	fmt.Fprintln(l.config.Stderr, date+"license-checker:error "+err.Error())
}
