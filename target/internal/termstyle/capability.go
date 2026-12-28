package termstyle

import (
	"regexp"
	"strconv"
	"strings"
	"theseus/license-checker/internal/jsvalue"
)

var teamcity = regexp.MustCompile(`^(9\.(0*[1-9]\d*)\.|\d{2,}\.)`)
var term256 = regexp.MustCompile(`(?i)-256(color)?$`)
var termBasic = regexp.MustCompile(`(?i)^screen|^xterm|^vt100|^vt220|^rxvt|color|ansi|cygwin|linux`)

func Level(argv []string, env map[string]string, tty bool) int {
	force := ForceColor(argv, env)
	if force != nil && !*force {
		return 0
	}
	for _, f := range []string{"color=16m", "color=full", "color=truecolor"} {
		if HasFlag(argv, f) {
			return 3
		}
	}
	if HasFlag(argv, "color=256") {
		return 2
	}
	if !tty && (force == nil || !*force) {
		return 0
	}
	min := 0
	if force != nil && *force {
		min = 1
	}
	if _, ok := env["CI"]; ok {
		for _, k := range []string{"TRAVIS", "CIRCLECI", "APPVEYOR", "GITLAB_CI"} {
			if _, yes := env[k]; yes {
				return 1
			}
		}
		if env["CI_NAME"] == "codeship" {
			return 1
		}
		return min
	}
	if v, ok := env["TEAMCITY_VERSION"]; ok {
		if teamcity.MatchString(v) {
			return 1
		}
		return 0
	}
	if env["COLORTERM"] == "truecolor" {
		return 3
	}
	if v, ok := env["TERM_PROGRAM"]; ok {
		switch v {
		case "iTerm.app":
			version := strings.TrimSpace(strings.Split(env["TERM_PROGRAM_VERSION"], ".")[0])
			i := 0
			if len(version) > 0 && (version[0] == '+' || version[0] == '-') {
				i++
			}
			for i < len(version) && version[i] >= '0' && version[i] <= '9' {
				i++
			}
			n, _ := strconv.Atoi(version[:i])
			if n >= 3 {
				return 3
			}
			return 2
		case "Apple_Terminal":
			return 2
		}
	}
	if term256.MatchString(env["TERM"]) {
		return 2
	}
	if termBasic.MatchString(env["TERM"]) {
		return 1
	}
	if _, ok := env["COLORTERM"]; ok {
		return 1
	}
	return min
}

func Capability(level int) jsvalue.Value {
	if level == 0 {
		return jsvalue.Bool(false)
	}
	o := jsvalue.NewObject()
	o.Set("level", jsvalue.Number(float64(level)))
	o.Set("hasBasic", jsvalue.Bool(true))
	o.Set("has256", jsvalue.Bool(level >= 2))
	o.Set("has16m", jsvalue.Bool(level >= 3))
	return jsvalue.ObjectValue(o)
}
