package style

import (
	"golang.org/x/term"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"theseus.local/licensechecker/model"
)

// IsTerminal is the architecture-approved native FD probe for environment capture.
func IsTerminal(fd int) bool { return term.IsTerminal(fd) }

// Detect uses the caller's captured argv/env/TTY; never probes the developer TTY.
func Detect(e model.Environment) Profile { return DetectPlatform(e, runtime.GOOS, "") }

// DetectPlatform makes platform and Windows release deterministic in tests.
// Windows behavior selects the Node>=8 branch of supports-color 5.5.0.
func DetectPlatform(e model.Environment, platform, release string) Profile {
	if platform == "windows" {
		platform = "win32"
	}
	env := e.Env
	force := 0 // 0 unspecified, -1 false, 1 true
	flag := func(name string) bool {
		for _, a := range e.Argv {
			if a == "--" {
				break
			}
			if a == "--"+name {
				return true
			}
		}
		return false
	}
	if flag("no-color") || flag("no-colors") || flag("color=false") {
		force = -1
	} else if flag("color") || flag("colors") || flag("color=true") || flag("color=always") {
		force = 1
	}
	if v, ok := env["FORCE_COLOR"]; ok {
		force = 1
		if v != "" && parseInt(v) == 0 {
			force = -1
		}
	}
	level := 0
	choose := func() int {
		if force < 0 {
			return 0
		}
		if flag("color=16m") || flag("color=full") || flag("color=truecolor") {
			return 3
		}
		if flag("color=256") {
			return 2
		}
		if !e.StdoutTTY && force != 1 {
			return 0
		}
		min := 0
		if force == 1 {
			min = 1
		}
		if platform == "win32" {
			r := strings.Split(release, ".")
			if len(r) >= 3 && parseInt(r[0]) >= 10 && parseInt(r[2]) >= 10586 {
				if parseInt(r[2]) >= 14931 {
					return 3
				}
				return 2
			}
			return 1
		}
		if _, ok := env["CI"]; ok {
			for _, k := range []string{"TRAVIS", "CIRCLECI", "APPVEYOR", "GITLAB_CI"} {
				if _, ok := env[k]; ok {
					return 1
				}
			}
			if env["CI_NAME"] == "codeship" {
				return 1
			}
			return min
		}
		if v, ok := env["TEAMCITY_VERSION"]; ok {
			if regexp.MustCompile(`^(9\.(0*[1-9]\d*)\.|\d{2,}\.)`).MatchString(v) {
				return 1
			}
			return 0
		}
		if env["COLORTERM"] == "truecolor" {
			return 3
		}
		switch env["TERM_PROGRAM"] {
		case "iTerm.app":
			if parseInt(env["TERM_PROGRAM_VERSION"]) >= 3 {
				return 3
			}
			return 2
		case "Apple_Terminal":
			return 2
		}
		if regexp.MustCompile(`(?i)-256(color)?$`).MatchString(env["TERM"]) {
			return 2
		}
		if regexp.MustCompile(`(?i)^screen|^xterm|^vt100|^vt220|^rxvt|color|ansi|cygwin|linux`).MatchString(env["TERM"]) {
			return 1
		}
		if _, ok := env["COLORTERM"]; ok {
			return 1
		}
		return min
	}
	level = choose()
	return Profile{Enabled: level > 0, Level: level, Platform: platform, Term: env["TERM"]}
}

// parseInt models the decimal prefix needed by supports-color. A nonnumeric
// value is NaN there (not equal to zero); -1 preserves that force-color choice.
func parseInt(s string) int {
	s = strings.TrimSpace(s)
	i := 0
	if len(s) > 0 && (s[0] == '+' || s[0] == '-') {
		i++
	}
	start := i
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == start {
		return -1
	}
	n, e := strconv.Atoi(s[:i])
	if e != nil {
		return -1
	}
	return n
}
