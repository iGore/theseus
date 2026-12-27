package argv

import (
	"path/filepath"
	"strings"
)

func ResolvePath(value, cwd, home string) string {
	if home != "" && strings.HasPrefix(value, "~/") {
		value = value[2:]
		if !filepath.IsAbs(value) {
			value = filepath.Join(home, value)
		}
	}
	if !filepath.IsAbs(value) {
		value = filepath.Join(cwd, value)
	}
	return filepath.Clean(value)
}

func Home(native func() (string, error), env map[string]string) func() string {
	var value string
	done := false
	return func() string {
		if done {
			return value
		}
		if native != nil {
			v, err := native()
			if err != nil {
				panic(err)
			}
			value = v
		} else if env["HOME"] != "" {
			value = env["HOME"]
		} else {
			for _, k := range []string{"LOGNAME", "USER", "LNAME", "USERNAME"} {
				if env[k] != "" {
					value = "/Users/" + env[k]
					break
				}
			}
		}
		done = true
		return value
	}
}
