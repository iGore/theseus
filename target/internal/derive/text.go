package derive

import (
	"strings"
	"theseus.local/licensechecker/model"
	"unicode/utf8"
)

// LicenseText uses original derivation args, not a later renderer selection.
func LicenseText(content string, args *model.Object) model.Value {
	if args == nil || model.Truthy(args.OrdinaryGet("csv")) {
		content = strings.ReplaceAll(content, `"`, `'`)
		content = strings.ReplaceAll(content, "\r\n", "\n")
		content = strings.NewReplacer("\n", " ", "\r", " ").Replace(content)
	}
	return model.StringValue(model.NewJSString(content).Trim())
}

// Copyright selects the first retained paragraph; duplicates only of that first
// paragraph are removed. It does not deduplicate the remainder globally.
func Copyright(content string) (model.Value, bool) {
	var kept []string
	for _, s := range strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n\n") {
		u := model.NewJSString(s)
		tail := u.Substring(1, u.Len()).String()
		if !strings.HasPrefix(tail, "opyright") || strings.HasPrefix(tail, "opyright notice") || strings.HasPrefix(tail, "opyright and related rights") {
			continue
		}
		if len(kept) == 0 || s != kept[0] {
			kept = append(kept, s)
		}
	}
	if len(kept) == 0 {
		return model.Undefined(), false
	}
	s := model.NewJSString(strings.ReplaceAll(kept[0], "\n", ". ")).Trim().String()
	if len(kept) > 1 {
		s += "*"
	}
	return model.String(s), true
}

// decodeUTF8 follows maximal-subpart replacement (Node Buffer.toString), not
// strings.ToValidUTF8's collapse of entire runs of invalid bytes.
// This isolated bridge is provisional until the shared fileio owner lands.
func decodeUTF8(b []byte) string {
	var out strings.Builder
	for len(b) > 0 {
		r, n := utf8.DecodeRune(b)
		if r != utf8.RuneError || n > 1 {
			out.WriteRune(r)
			b = b[n:]
			continue
		}
		n = 1
		want := 0
		switch {
		case b[0] >= 0xc2 && b[0] <= 0xdf:
			want = 2
		case b[0] >= 0xe0 && b[0] <= 0xef:
			want = 3
		case b[0] >= 0xf0 && b[0] <= 0xf4:
			want = 4
		}
		for n < want && n < len(b) {
			c := b[n]
			if c < 0x80 || c > 0xbf {
				break
			}
			if n == 1 && (b[0] == 0xe0 && c < 0xa0 || b[0] == 0xed && c >= 0xa0 || b[0] == 0xf0 && c < 0x90 || b[0] == 0xf4 && c >= 0x90) {
				break
			}
			n++
		}
		out.WriteRune(utf8.RuneError)
		b = b[n:]
	}
	return out.String()
}
