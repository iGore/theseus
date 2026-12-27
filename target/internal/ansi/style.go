package ansi

import (
	"regexp"
	"strings"
)

type Style struct{ Open, Close string }

var (
	Bold  = Style{"\x1b[1m", "\x1b[22m"}
	Dim   = Style{"\x1b[2m", "\x1b[22m"}
	Red   = Style{"\x1b[31m", "\x1b[39m"}
	Green = Style{"\x1b[32m", "\x1b[39m"}
	Blue  = Style{"\x1b[34m", "\x1b[39m"}
)

var lineBreak = regexp.MustCompile(`\r?\n`)

func (c Capability) Style(text string, styles ...Style) string {
	if !c.Enabled || c.Level <= 0 || text == "" {
		return text
	}
	for i := len(styles) - 1; i >= 0; i-- {
		s := styles[i]
		text = s.Open + strings.ReplaceAll(text, s.Close, s.Open) + s.Close
		text = lineBreak.ReplaceAllStringFunc(text, func(line string) string { return s.Close + line + s.Open })
	}
	return text
}
