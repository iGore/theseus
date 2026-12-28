// Package npmmanifest implements npm package manifest compatibility.
package npmmanifest

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"theseus/license-checker/internal/jsvalue"
)

type DocumentError struct{ Code, File, Message string }

func (e *DocumentError) Error() string { return e.Message }

var tokenMessage = regexp.MustCompile(`^Unexpected token (.) in JSON at position ([0-9]+)$`)

func ParseDocument(input []byte, file string) (jsvalue.Value, error) {
	text := string(bytes.TrimPrefix(input, []byte{0xef, 0xbb, 0xbf}))
	v := jsvalue.ParseJSON([]byte(text))
	if v.Kind != jsvalue.ErrorKind {
		return v, nil
	}
	messageValue, _ := v.Object.Get("message")
	msg := messageValue.Text
	if text == "" {
		msg += " while parsing empty string"
	} else {
		r := []rune(text)
		idx := len(r) - 1
		if m := tokenMessage.FindStringSubmatch(msg); m != nil {
			idx, _ = strconv.Atoi(m[2])
			msg = strings.Replace(msg, "Unexpected token "+m[1], fmt.Sprintf("Unexpected token %s (0x%02X)", strconv.Quote(m[1]), []rune(m[1])[0]), 1)
		}
		start, end := idx-20, idx+20
		if start < 0 {
			start = 0
		}
		if end > len(r) {
			end = len(r)
		}
		if start > end {
			start = end
		}
		slice := string(r[start:end])
		if start > 0 {
			slice = "..." + slice
		}
		if end < len(r) {
			slice += "..."
		}
		near := ""
		if slice != text {
			near = "near "
		}
		msg += " while parsing " + near + strconv.Quote(slice)
	}
	return jsvalue.Undefined(), &DocumentError{Code: "EJSONPARSE", File: file, Message: "Failed to parse json\n" + msg}
}

var embeddedStart = regexp.MustCompile(`(?m)^/\*\*package(?:\s|$)`)
var embeddedEnd = regexp.MustCompile(`(?m)\*\*/$`)
var embeddedStar = regexp.MustCompile(`(?m)^\s*\*`)

func ParseEmbedded(data []byte) (jsvalue.Value, error) {
	s := string(data)
	start := embeddedStart.FindStringIndex(s)
	if start == nil {
		return jsvalue.Undefined(), fmt.Errorf("no embedded package")
	}
	s = s[start[1]:]
	end := embeddedEnd.FindStringIndex(s)
	if end == nil {
		return jsvalue.Undefined(), fmt.Errorf("no embedded package")
	}
	s = embeddedStar.ReplaceAllString(s[:end[0]], "")
	return ParseDocument([]byte(s), "")
}
