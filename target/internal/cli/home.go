package cli

import (
	"path/filepath"
	"strings"
	"sync"
)

// Home memoizes the indexed osenv/os-homedir provider on first access.
type Home struct {
	once     sync.Once
	provider func() string
	value    string
}

func NewHome(provider func() string) *Home { return &Home{provider: provider} }
func (h *Home) Get() string                { h.once.Do(func() { h.value = h.provider() }); return h.value }

func ResolvePath(value, cwd, home string) string {
	if home != "" && strings.HasPrefix(value, "~/") {
		return filepath.Join(home, value[2:])
	}
	if filepath.IsAbs(value) {
		return filepath.Clean(value)
	}
	return filepath.Join(cwd, value)
}
