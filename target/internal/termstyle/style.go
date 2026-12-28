package termstyle

import (
	"fmt"
	"regexp"
	"strings"
)

// Static SGR pairs from ansi-styles 3.2.1.
var styles = map[string][2]int{"reset": {0, 0}, "bold": {1, 22}, "dim": {2, 22}, "italic": {3, 23}, "underline": {4, 24}, "inverse": {7, 27}, "hidden": {8, 28}, "strikethrough": {9, 29}, "black": {30, 39}, "red": {31, 39}, "green": {32, 39}, "yellow": {33, 39}, "blue": {34, 39}, "magenta": {35, 39}, "cyan": {36, 39}, "white": {37, 39}, "gray": {90, 39}, "grey": {90, 39}, "redBright": {91, 39}, "greenBright": {92, 39}, "yellowBright": {93, 39}, "blueBright": {94, 39}, "magentaBright": {95, 39}, "cyanBright": {96, 39}, "whiteBright": {97, 39}, "bgBlack": {40, 49}, "bgRed": {41, 49}, "bgGreen": {42, 49}, "bgYellow": {43, 49}, "bgBlue": {44, 49}, "bgMagenta": {45, 49}, "bgCyan": {46, 49}, "bgWhite": {47, 49}, "bgBlackBright": {100, 49}, "bgRedBright": {101, 49}, "bgGreenBright": {102, 49}, "bgYellowBright": {103, 49}, "bgBlueBright": {104, 49}, "bgMagentaBright": {105, 49}, "bgCyanBright": {106, 49}, "bgWhiteBright": {107, 49}}
var newline = regexp.MustCompile(`\r?\n`)

func (s State) Wrap(style, text string) string {
	if !s.Stdout.Enabled || s.Stdout.Level <= 0 || text == "" {
		if style == "visible" {
			return ""
		}
		return text
	}
	if style == "visible" {
		return text
	}
	pair, ok := styles[style]
	if !ok {
		return text
	}
	open := fmt.Sprintf("\x1b[%dm", pair[0])
	close := fmt.Sprintf("\x1b[%dm", pair[1])
	out := open + strings.ReplaceAll(text, close, open) + close
	return newline.ReplaceAllStringFunc(out, func(v string) string { return close + v + open })
}
