package argv

import (
	"bytes"
	"encoding/json"
	"strings"
	"theseus/license-checker/internal/jsvalue"
)

func ArgvString(original []string) string {
	parts := make([]string, len(original))
	for i, s := range original {
		var b bytes.Buffer
		e := json.NewEncoder(&b)
		e.SetEscapeHTML(false)
		_ = e.Encode(s)
		text := strings.TrimSuffix(b.String(), "\n")
		text = strings.ReplaceAll(text, `\u2028`, "\u2028")
		text = strings.ReplaceAll(text, `\u2029`, "\u2029")
		parts[i] = text
	}
	return strings.Join(parts, " ")
}

func (p *Parser) Has(name string) bool {
	for _, s := range p.Raw(nil).Cooked {
		if s == "--"+name || s == "--no-"+name {
			return true
		}
	}
	return false
}

func (p *Parser) Parse(args []string) *jsvalue.Object {
	return p.Defaults(p.Clean(args))
}
