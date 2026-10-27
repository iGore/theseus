package render

import (
	"strings"
	"theseus.local/licensechecker/model"
)

// AsMarkdown returns the helper template without its CLI-only final LF.
func AsMarkdown(records *model.Object, format model.Value) (string, error) {
	keys, e := customKeys(format)
	if e != nil {
		return "", e
	}
	lines := []string{}
	for _, k := range records.Keys() {
		record := records.Get(k)
		v, e := model.Property(record, "repository")
		if e != nil {
			return "", e
		}
		repository, e := text(v)
		if e != nil {
			return "", e
		}
		heading := "[" + keyText(k) + "](" + repository + ")"
		if len(keys) > 0 {
			lines = append(lines, " - **"+heading+"**")
			for _, f := range keys {
				v, e := model.Property(record, f)
				if e != nil {
					return "", e
				}
				s, e := text(v)
				if e != nil {
					return "", e
				}
				lines = append(lines, "    - "+keyText(f)+": "+s)
			}
		} else {
			v, e := model.Property(record, "licenses")
			if e != nil {
				return "", e
			}
			s, e := text(v)
			if e != nil {
				return "", e
			}
			lines = append(lines, heading+" - "+s)
		}
	}
	return strings.Join(lines, "\n"), nil
}
