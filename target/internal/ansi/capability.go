package ansi

import (
	"regexp"
	"strconv"
	"strings"
)

type Inputs struct {
	Args []string
	Env  map[string]string
	TTY  bool
}

type ColorSupport struct {
	Level                    int
	HasBasic, Has256, Has16m bool
}

type Capability struct {
	SupportsColor *ColorSupport
	Level         int
	Enabled       bool
}

func New(input Inputs) Capability {
	level := DetectLevel(input)
	c := Capability{Level: level, Enabled: level > 0}
	if level > 0 {
		c.SupportsColor = &ColorSupport{Level: level, HasBasic: true, Has256: level >= 2, Has16m: level >= 3}
	}
	return c
}

var decimalPrefix = regexp.MustCompile(`^[\t\n\v\f\r ]*([+-]?[0-9]+)`)
var teamCity = regexp.MustCompile(`^(9\.(0*[1-9][0-9]*)\.|[0-9]{2,}\.)`)
var terminal256 = regexp.MustCompile(`(?i)-256(color)?$`)
var terminalBasic = regexp.MustCompile(`(?i)^screen|^xterm|^vt100|^vt220|^rxvt|color|ansi|cygwin|linux`)

func decimal(s string) (int64, bool) {
	m := decimalPrefix.FindStringSubmatch(s)
	if len(m) == 0 {
		return 0, false
	}
	n, err := strconv.ParseInt(m[1], 10, 64)
	if err != nil {
		if strings.TrimLeft(m[1], "+-0") == "" {
			return 0, true
		}
		return 1, true
	}
	return n, true
}

func DetectLevel(input Inputs) int {
	has := func(flag string) bool { return HasFlag(flag, input.Args) }
	force := -1
	if has("no-color") || has("no-colors") || has("color=false") {
		force = 0
	} else if has("color") || has("colors") || has("color=true") || has("color=always") {
		force = 1
	}
	env := input.Env
	if v, ok := env["FORCE_COLOR"]; ok {
		n, parsed := decimal(v)
		if v == "" || !parsed || n != 0 {
			force = 1
		} else {
			force = 0
		}
	}
	if force == 0 {
		return 0
	}
	if has("color=16m") || has("color=full") || has("color=truecolor") {
		return 3
	}
	if has("color=256") {
		return 2
	}
	if !input.TTY && force != 1 {
		return 0
	}
	min := 0
	if force == 1 {
		min = 1
	}
	if _, ok := env["CI"]; ok {
		for _, k := range []string{"TRAVIS", "CIRCLECI", "APPVEYOR", "GITLAB_CI"} {
			if _, present := env[k]; present {
				return 1
			}
		}
		if env["CI_NAME"] == "codeship" {
			return 1
		}
		return min
	}
	if v, ok := env["TEAMCITY_VERSION"]; ok {
		if teamCity.MatchString(v) {
			return 1
		}
		return 0
	}
	if env["COLORTERM"] == "truecolor" {
		return 3
	}
	switch env["TERM_PROGRAM"] {
	case "iTerm.app":
		v, ok := decimal(strings.Split(env["TERM_PROGRAM_VERSION"], ".")[0])
		if ok && v >= 3 {
			return 3
		}
		return 2
	case "Apple_Terminal":
		return 2
	}
	term := env["TERM"]
	if terminal256.MatchString(term) {
		return 2
	}
	if terminalBasic.MatchString(term) {
		return 1
	}
	if _, ok := env["COLORTERM"]; ok {
		return 1
	}
	return min
}

func HasFlag(flag string, argv []string) bool {
	if !strings.HasPrefix(flag, "-") {
		if len(flag) == 1 {
			flag = "-" + flag
		} else {
			flag = "--" + flag
		}
	}
	for _, arg := range argv {
		if arg == "--" {
			return false
		}
		if arg == flag {
			return true
		}
	}
	return false
}
