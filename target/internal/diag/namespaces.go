package diag

import (
	"fmt"
	"io"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Env map[string]string
type Namespaces struct {
	env          Env
	options      map[string]string
	console      *Console
	enabled      bool
	errorEnabled bool
	clock        func() time.Time
	lastError    int64
	stderrTTY    bool
}

func NewNamespaces(env Env, console *Console, stderrTTY ...bool) *Namespaces {
	n := &Namespaces{env: env, console: console, clock: time.Now}
	if len(stderrTTY) > 0 {
		n.stderrTTY = stderrTTY[0]
	}
	keys := make([]string, 0, len(env))
	for k := range env {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	n.options = make(map[string]string)
	for _, k := range keys {
		n.options[strings.ToLower(k)] = env[k]
	}
	names := []string{"license-checker:log", "license-checker:error"}
	var enabled, skipped [2]bool
	for _, p := range strings.FieldsFunc(env["DEBUG"], func(r rune) bool {
		return r == ',' || r >= 0x09 && r <= 0x0d || r == 0x20 || r == 0xa0 || r == 0x1680 ||
			r >= 0x2000 && r <= 0x200a || r == 0x2028 || r == 0x2029 ||
			r == 0x202f || r == 0x205f || r == 0x3000 || r == 0xfeff
	}) {
		skip := strings.HasPrefix(p, "-")
		p = strings.TrimPrefix(p, "-")
		re, err := regexp.Compile("^" + strings.ReplaceAll(p, "*", ".*?") + "$")
		for i, name := range names {
			if err == nil && re.MatchString(name) {
				if skip {
					skipped[i] = true
				} else {
					enabled[i] = true
				}
			}
		}
	}
	n.enabled = enabled[0] && !skipped[0]
	n.errorEnabled = enabled[1] && !skipped[1]
	return n
}

// NewNamespacesOrdered preserves the source environment enumeration order.
func NewNamespacesOrdered(entries []string, console *Console, stderrTTY ...bool) *Namespaces {
	env := Env{}
	for _, entry := range entries {
		k, v, ok := strings.Cut(entry, "=")
		if ok {
			env[k] = v
		}
	}
	n := NewNamespaces(env, console, stderrTTY...)
	n.options = make(map[string]string)
	for _, entry := range entries {
		k, v, ok := strings.Cut(entry, "=")
		if ok {
			n.options[strings.ToLower(k)] = v
		}
	}
	return n
}

func (n *Namespaces) Scan(start string) {
	n.Log("scanning " + start)
}

func (n *Namespaces) Log(parts ...string) {
	if !n.enabled {
		return
	}
	prefix := ""
	if n.env["DEBUG_HIDE_DATE"] == "" || n.env["DEBUG_HIDE_DATE"] == "0" || n.env["DEBUG_HIDE_DATE"] == "false" {
		prefix = time.Now().UTC().Format("2006-01-02T15:04:05.000Z") + " "
	}
	_, _ = io.WriteString(n.console.stdout, prefix+"license-checker:log "+strings.Join(parts, " ")+"\n")
}

func (n *Namespaces) Error(err error) {
	if !n.errorEnabled {
		return
	}
	now := n.clock()
	ms := now.UnixMilli()
	diff := int64(0)
	if n.lastError != 0 {
		diff = ms - n.lastError
	}
	n.lastError = ms
	message := "Error: " + err.Error()
	if n.option("colors") {
		prefix := "  \x1b[34;1mlicense-checker:error \x1b[0m"
		message = prefix + strings.ReplaceAll(message, "\n", "\n"+prefix)
		_, _ = io.WriteString(n.console.stderr, message+" \x1b[34m+"+debugDuration(diff)+"\x1b[0m\n")
		return
	}
	prefix := ""
	if !n.option("hide_date") {
		prefix = now.UTC().Format("2006-01-02T15:04:05.000Z") + " "
	}
	_, _ = io.WriteString(n.console.stderr, prefix+"license-checker:error "+message+"\n")
}

func (n *Namespaces) option(name string) bool {
	value, found := n.options[strings.ToLower("DEBUG_"+name)]
	if !found {
		return name == "colors" && n.stderrTTY
	}
	switch strings.ToLower(value) {
	case "yes", "on", "true", "enabled":
		return true
	case "no", "off", "false", "disabled", "null", "":
		return false
	}
	num, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	return err == nil && num != 0 && !math.IsNaN(num)
}

func debugDuration(ms int64) string {
	for _, unit := range []struct {
		value float64
		label string
	}{{86400000, "d"}, {3600000, "h"}, {60000, "m"}, {1000, "s"}} {
		if math.Abs(float64(ms)) >= unit.value {
			return fmt.Sprintf("%.0f%s", math.Floor(float64(ms)/unit.value+0.5), unit.label)
		}
	}
	return strconv.FormatInt(ms, 10) + "ms"
}
