package npmgraph

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"syscall"
	"unicode/utf16"

	"github.com/dlclark/regexp2"
	"golang.org/x/text/cases"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

type matchOptions struct {
	dot, nocase, noglobstar, noext, nobrace, nonegate, nocomment, partial, matchBase, flipNegate bool
	maxGlobstarRecursion                                                                         *int
}

type segmentPattern struct {
	literal  string
	regexp   *regexp2.Regexp
	globstar bool
	magic    bool
	nocase   bool
	raw      string
	dot      bool
}

func (s segmentPattern) matches(value string) bool {
	if s.regexp == nil {
		return s.literal == value
	}
	ok, err := s.regexp.MatchString(regexpUTF16(value, s.nocase))
	return err == nil && ok
}

// regexp2 works in Unicode code points; JavaScript's non-u regular expressions
// operate on UTF-16 code units. Surrogates are mapped into unused scalars.
func regexpUTF16(s string, nocase bool) string {
	units := utf16.Encode([]rune(s))
	out := make([]rune, len(units))
	upper := cases.Upper(language.Und)
	for i, unit := range units {
		if unit >= 0xD800 && unit <= 0xDFFF {
			out[i] = 0x100000 + rune(unit-0xD800)
		} else if nocase && unit >= 0x80 && unit != 0x2028 && unit != 0x2029 {
			// Non-u JavaScript canonicalization never maps non-ASCII to ASCII,
			// and ignores case expansions consisting of multiple code units.
			fold := utf16.Encode([]rune(upper.String(string(rune(unit)))))
			canonical := unit
			if len(fold) == 1 && fold[0] >= 0x80 {
				canonical = fold[0]
			}
			out[i] = 0x20000 + rune(canonical)
		} else {
			out[i] = rune(unit)
		}
	}
	return string(out)
}

type extglobFrame struct {
	kind                  byte
	start, reStart, reEnd int
	open, close           string
}

// Expand non-ASCII class ranges before mapping JavaScript canonical code units.
// Mapping only the endpoints would incorrectly include intervening code points.
func expandCaseClassRanges(body string) string {
	r := []rune(body)
	var out strings.Builder
	for i := 0; i < len(r); i++ {
		if r[i] == '\\' && i+1 < len(r) {
			out.WriteRune(r[i])
			i++
			out.WriteRune(r[i])
			continue
		}
		if i+2 < len(r) && r[i+1] == '-' && r[i] <= r[i+2] &&
			r[i+2] >= 0x80 && r[i+2] < 0xD800 && r[i] >= 0 {
			for unit := r[i]; unit <= r[i+2]; unit++ {
				if unit < 0x80 {
					fmt.Fprintf(&out, `\u%04x`, unit)
				} else {
					out.WriteRune(unit)
				}
			}
			i += 2
			continue
		}
		out.WriteRune(r[i])
	}
	return out.String()
}

var extglobTypes = map[byte][2]string{
	'!': {"(?:(?!(?:", "))[^/]*?)"}, '?': {"(?:", ")?"},
	'+': {"(?:", ")+"}, '*': {"(?:", ")*"}, '@': {"(?:", ")"},
}

func parseNpmPatternSegment(segment string, options matchOptions) (segmentPattern, error) {
	pattern, _, err := parseNpmSegment(segment, options, false)
	pattern.raw, pattern.dot = segment, options.dot
	return pattern, err
}

var slashParts = regexp.MustCompile(`/+`)
var expandableBrace = regexp.MustCompile("\\{[^\\{\\r\\n\\x{2028}\\x{2029}]*\\}")

func compileNpmPattern(pattern string, options matchOptions) ([][]segmentPattern, error) {
	if len(utf16.Encode([]rune(pattern))) > 65536 {
		return nil, fmt.Errorf("TypeError: pattern is too long")
	}
	pattern = strings.TrimSpace(pattern)
	if !options.nocomment && strings.HasPrefix(pattern, "#") {
		return [][]segmentPattern{}, nil
	}
	if pattern == "" {
		return [][]segmentPattern{}, nil
	}
	if !options.nonegate {
		pattern = strings.TrimLeft(pattern, "!")
	}
	alternatives := []string{pattern}
	if !options.nobrace && expandableBrace.MatchString(pattern) {
		alternatives = expandBraceTop(pattern)
	}
	result := make([][]segmentPattern, 0, len(alternatives))
	for _, alternative := range alternatives {
		pieces := slashParts.Split(alternative, -1)
		compiled := make([]segmentPattern, 0, len(pieces))
		for _, piece := range pieces {
			segment, err := parseNpmPatternSegment(piece, options)
			if err != nil {
				return nil, err
			}
			compiled = append(compiled, segment)
		}
		result = append(result, compiled)
	}
	return result, nil
}

func matchNpmOne(path []string, pattern []segmentPattern, partial bool, fi, pi int) bool {
	for fi < len(path) && pi < len(pattern) {
		if pattern[pi].globstar || !pattern[pi].matches(path[fi]) {
			return false
		}
		fi++
		pi++
	}
	if fi == len(path) && pi == len(pattern) {
		return true
	}
	if fi == len(path) {
		return partial
	}
	if pi == len(pattern) {
		return fi == len(path)-1 && path[fi] == ""
	}
	return false
}

func matchNpmSegments(pattern []segmentPattern, path []string, options matchOptions) bool {
	first, last := -1, -1
	for i, part := range pattern {
		if part.globstar {
			first = i
			break
		}
	}
	if first < 0 {
		return matchNpmOne(path, pattern, options.partial, 0, 0)
	}
	for i := len(pattern) - 1; i >= 0; i-- {
		if pattern[i].globstar {
			last = i
			break
		}
	}
	head := pattern[:first]
	var body, tail []segmentPattern
	if options.partial {
		body = pattern[first+1:]
	} else {
		body = pattern[first+1 : last+1]
		if len(body) > 0 {
			body = body[:len(body)-1]
		}
		tail = pattern[last+1:]
	}
	fi := 0
	if len(head) > 0 {
		end := min(len(path), len(head))
		if !matchNpmOne(path[:end], head, options.partial, 0, 0) {
			return false
		}
		fi += len(head)
	}
	tailMatch := 0
	if len(tail) > 0 {
		if len(tail)+fi > len(path) {
			return false
		}
		start := len(path) - len(tail)
		if matchNpmOne(path, tail, options.partial, start, 0) {
			tailMatch = len(tail)
		} else {
			if len(path) == 0 || path[len(path)-1] != "" || fi+len(tail) == len(path) {
				return false
			}
			start--
			if !matchNpmOne(path, tail, options.partial, start, 0) {
				return false
			}
			tailMatch = len(tail) + 1
		}
	}
	bad := func(s string) bool { return s == "." || s == ".." || (!options.dot && strings.HasPrefix(s, ".")) }
	if len(body) == 0 {
		saw := tailMatch > 0
		for i := fi; i < len(path)-tailMatch; i++ {
			saw = true
			if bad(path[i]) {
				return false
			}
		}
		return options.partial || saw
	}
	type bodySection struct {
		pattern []segmentPattern
		after   int
	}
	sections := []bodySection{{}}
	nonParts := 0
	sums := []int{0}
	for _, part := range body {
		if part.globstar {
			sums = append(sums, nonParts)
			sections = append(sections, bodySection{})
		} else {
			sections[len(sections)-1].pattern = append(sections[len(sections)-1].pattern, part)
			nonParts++
		}
	}
	index := len(sections) - 1
	for i := range sections {
		sections[i].after = len(path) - tailMatch - (sums[index] + len(sections[i].pattern))
		index--
	}
	limit := 200
	if options.maxGlobstarRecursion != nil {
		limit = *options.maxGlobstarRecursion
	}
	var walk func(int, int, int, bool) int
	walk = func(fileIndex, bodyIndex, depth int, saw bool) int {
		if bodyIndex >= len(sections) {
			for i := fileIndex; i < len(path); i++ {
				saw = true
				if bad(path[i]) {
					return 0
				}
			}
			if saw {
				return 1
			}
			return 0
		}
		section := sections[bodyIndex]
		for fileIndex <= section.after {
			end := min(len(path), fileIndex+len(section.pattern))
			if matchNpmOne(path[:end], section.pattern, options.partial, fileIndex, 0) && depth < limit {
				sub := walk(fileIndex+len(section.pattern), bodyIndex+1, depth+1, saw)
				if sub != 0 {
					return sub
				}
			}
			if bad(path[fileIndex]) {
				return 0
			}
			fileIndex++
		}
		if options.partial {
			return 1
		}
		return -1
	}
	return walk(fi, 0, 0, tailMatch > 0) > 0
}

func parseNpmSegment(segment string, options matchOptions, subparse bool) (segmentPattern, string, error) {
	if len(utf16.Encode([]rune(segment))) > 65536 {
		return segmentPattern{}, "", fmt.Errorf("TypeError: pattern is too long")
	}
	if !subparse && segment == "**" && !options.noglobstar {
		return segmentPattern{globstar: true}, "", nil
	}
	if !subparse && segment == "" {
		return segmentPattern{literal: ""}, "", nil
	}
	re := ""
	hasMagic := options.nocase
	escaping, inClass := false, false
	var state byte
	classStart, reClassStart := -1, -1
	var stack []extglobFrame
	var negative []extglobFrame
	clear := func() {
		switch state {
		case '*':
			re += `[^/]*?`
			hasMagic = true
		case '?':
			re += `[^/]`
			hasMagic = true
		case 0:
		default:
			re += `\` + string(state)
		}
		state = 0
	}
	special := func(c byte) bool { return strings.ContainsRune(`().*{}+?[]^$\!`, rune(c)) }
	for i := 0; i < len(segment); i++ {
		c := segment[i]
		if escaping && special(c) {
			re += `\` + string(c)
			escaping = false
			continue
		}
		switch c {
		case '/':
			return segmentPattern{}, "", fmt.Errorf("invalid segment")
		case '\\':
			clear()
			escaping = true
		case '?', '*', '+', '@', '!':
			if inClass {
				if c == '!' && i == classStart+1 {
					c = '^'
				}
				re += string(c)
				continue
			}
			if c == '*' && state == '*' {
				continue
			}
			clear()
			state = c
			if options.noext {
				clear()
			}
		case '(':
			if inClass {
				re += "("
				continue
			}
			if state == 0 {
				re += `\(`
				continue
			}
			t := extglobTypes[state]
			stack = append(stack, extglobFrame{kind: state, start: i - 1, reStart: len(re), open: t[0], close: t[1]})
			re += t[0]
			state = 0
		case ')':
			if inClass || len(stack) == 0 {
				re += `\)`
				continue
			}
			clear()
			hasMagic = true
			frame := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			re += frame.close
			frame.reEnd = len(re)
			if frame.kind == '!' {
				negative = append(negative, frame)
			}
		case '|':
			if inClass || len(stack) == 0 || escaping {
				re += `\|`
				escaping = false
				continue
			}
			clear()
			re += "|"
		case '[':
			clear()
			if inClass {
				re += `\[`
				continue
			}
			inClass = true
			classStart = i
			reClassStart = len(re)
			re += "["
		case ']':
			if i == classStart+1 || !inClass {
				re += `\]`
				escaping = false
				continue
			}
			cs := segment[classStart+1 : i]
			if _, err := regexp2.Compile("["+cs+"]", regexp2.ECMAScript); err != nil {
				parsed, inner, innerErr := parseNpmSegment(cs, options, true)
				if innerErr != nil {
					return segmentPattern{}, "", innerErr
				}
				re = re[:reClassStart] + `\[` + inner + `\]`
				hasMagic = hasMagic || parsed.magic
				inClass = false
				continue
			}
			hasMagic = true
			inClass = false
			if options.nocase {
				re = re[:reClassStart+1] + expandCaseClassRanges(re[reClassStart+1:]) + "]"
			} else {
				re += "]"
			}
		default:
			clear()
			if escaping {
				escaping = false
			} else if special(c) && !(c == '^' && inClass) {
				re += `\`
			}
			re += string([]byte{c})
		}
	}
	if inClass {
		cs := segment[classStart+1:]
		parsed, inner, err := parseNpmSegment(cs, options, true)
		if err != nil {
			return segmentPattern{}, "", err
		}
		re = re[:reClassStart] + `\[` + inner
		hasMagic = hasMagic || parsed.magic
	}
	for len(stack) > 0 {
		frame := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		tail := re[frame.reStart+len(frame.open):]
		var escaped strings.Builder
		for i := 0; i < len(tail); {
			if tail[i] != '\\' && tail[i] != '|' {
				escaped.WriteByte(tail[i])
				i++
				continue
			}
			j := i
			for j < len(tail) && tail[j] == '\\' {
				j++
			}
			if j < len(tail) && tail[j] == '|' {
				n := j - i
				matched := min(n, 129)
				for k := 0; k < n-matched; k++ {
					escaped.WriteByte('\\')
				}
				for k := 0; k < matched/2*4; k++ {
					escaped.WriteByte('\\')
				}
				escaped.WriteByte('\\')
				escaped.WriteByte('|')
				i = j + 1
			} else {
				escaped.WriteString(tail[i:j])
				if j == i {
					escaped.WriteByte(tail[i])
					i++
				} else {
					i = j
				}
			}
		}
		t := `\` + string(frame.kind)
		if frame.kind == '*' {
			t = `[^/]*?`
		} else if frame.kind == '?' {
			t = `[^/]`
		}
		hasMagic = true
		re = re[:frame.reStart] + t + `\(` + escaped.String()
	}
	clear()
	if escaping {
		re += `\\`
	}
	addStart := len(re) > 0 && (re[0] == '[' || re[0] == '.' || re[0] == '(')
	for i := len(negative) - 1; i >= 0; i-- {
		n := negative[i]
		slice := func(start, end int) string {
			start = min(max(start, 0), len(re))
			end = min(max(end, 0), len(re))
			if end < start {
				end = start
			}
			return re[start:end]
		}
		before := slice(0, n.reStart)
		first := slice(n.reStart, n.reEnd-8)
		last := slice(n.reEnd-8, n.reEnd)
		after := slice(n.reEnd, len(re))
		last += after
		remaining := after
		for count := strings.Count(before, "("); count > 0; count-- {
			j := strings.IndexByte(remaining, ')')
			if j < 0 {
				break
			}
			end := j + 1
			if end < len(remaining) && strings.ContainsRune("+*?", rune(remaining[end])) {
				end++
			}
			remaining = remaining[:j] + remaining[end:]
		}
		dollar := ""
		if remaining == "" && !subparse {
			dollar = "$"
		}
		re = before + first + remaining + dollar + last
	}
	if re != "" && hasMagic {
		re = `(?=.)` + re
	}
	if addStart {
		if strings.HasPrefix(segment, ".") {
		} else if options.dot {
			re = `(?!(?:^|\/)\.{1,2}(?:$|\/))` + re
		} else {
			re = `(?!\.)` + re
		}
	}
	if subparse {
		return segmentPattern{literal: re, magic: hasMagic}, re, nil
	}
	if !hasMagic {
		var b strings.Builder
		for i := 0; i < len(segment); i++ {
			if segment[i] == '\\' && i+1 < len(segment) {
				i++
			}
			b.WriteByte(segment[i])
		}
		return segmentPattern{literal: b.String()}, re, nil
	}
	flags := regexp2.RegexOptions(regexp2.ECMAScript)
	if options.nocase {
		flags |= regexp2.IgnoreCase
	}
	re = strings.ReplaceAll(re, "(?=.)", "(?=[^\n\r\u2028\u2029])")
	compiled, err := regexp2.Compile(regexpUTF16("^"+re+"$", options.nocase), flags)
	if err != nil {
		compiled, _ = regexp2.Compile(`$.`, flags)
	}
	return segmentPattern{regexp: compiled, magic: true, nocase: options.nocase}, re, nil
}

func matchNpmPattern(pattern, name string) bool {
	if len(utf16.Encode([]rune(pattern))) > 65536 {
		panic("TypeError: pattern is too long")
	}
	if strings.HasPrefix(pattern, "#") {
		return false
	}
	pattern = strings.TrimSpace(pattern)
	if strings.HasPrefix(pattern, "#") {
		return false
	}
	if pattern == "" {
		return name == ""
	}
	negate := false
	for _, c := range pattern {
		if c != '!' {
			break
		}
		negate = !negate
	}
	patterns, err := compileNpmPattern(pattern, matchOptions{})
	if err != nil {
		panic(err)
	}
	parts := slashParts.Split(name, -1)
	for _, compiled := range patterns {
		if matchNpmSegments(compiled, parts, matchOptions{}) {
			return !negate
		}
	}
	return negate
}

// globManifestFiles evaluates a manifest-relative pattern against its directory.
func globManifestFiles(dir, pattern string) ([]string, error) {
	return globManifestFilesWithOptions(dir, pattern, false, false)
}

func globManifestFilesWithOptions(dir, pattern string, nocase, mark bool) ([]string, error) {
	alternatives, err := compileNpmPattern(pattern, matchOptions{nonegate: true, nocomment: true, nocase: nocase})
	if err != nil {
		return nil, err
	}
	out := []string{}
	seen := map[string]bool{}
	for _, alternative := range alternatives {
		matches, err := globWalkWithMark(dir, alternative, mark)
		if err != nil {
			return nil, err
		}
		for _, match := range matches {
			if !seen[match] {
				seen[match] = true
				out = append(out, match)
			}
		}
	}
	sortGlobMatches(out)
	return out, nil
}

func ignorableGlobRead(err error) bool {
	return os.IsNotExist(err) || errors.Is(err, syscall.ELOOP) || errors.Is(err, syscall.ENAMETOOLONG)
}

func sortGlobMatches(names []string) {
	collate.New(language.English).SortStrings(names)
}
