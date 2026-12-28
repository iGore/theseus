package evidence

import (
	"regexp"
	"strings"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/spdx"
)

type classificationRule struct {
	pattern *regexp.Regexp
	result  string
}

func rx(s string) *regexp.Regexp { return regexp.MustCompile(s) }

var classificationRules = []classificationRule{
	{rx(`The ISC License`), "ISC*"}, {rx(`ermission is hereby granted, free of charge, to any`), "MIT*"}, {rx(`edistribution and use in source and binary forms, with or withou`), "BSD*"}, {rx(`edistribution and use of this software in source and binary forms, with or withou`), "BSD-Source-Code*"}, {rx(`DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE`), "WTFPL*"}, {rx(`\bISC\b`), "ISC*"}, {rx(`\bMIT\b`), "MIT*"}, {rx(`\bBSD\b`), "BSD*"}, {rx(`\bWTFPL\b`), "WTFPL*"}, {rx(`\bApache License\b`), "Apache*"},
	{rx(`(?i)The\s+person\s+who\s+associated\s+a\s+work\s+with\s+this\s+deed\s+has\s+dedicated\s+the\s+work\s+to\s+the\s+public\s+domain\s+by\s+waiving\s+all\s+of\s+his\s+or\s+her\s+rights\s+to\s+the\s+work\s+worldwide\s+under\s+copyright\s+law,\s+including\s+all\s+related\s+and\s+neighboring\s+rights,\s+to\s+the\s+extent\s+allowed\s+by\s+law.\s+You\s+can\s+copy,\s+modify,\s+distribute\s+and\s+perform\s+the\s+work,\s+even\s+for\s+commercial\s+purposes,\s+all\s+without\s+asking\s+permission.`), "CC0-1.0*"}}
var gplPattern = rx(`(?i)\bGNU GENERAL PUBLIC LICENSE\s*Version ([^,]*)`)
var lgplPattern = rx(`(?i)(?:LESSER|LIBRARY) GENERAL PUBLIC LICENSE\s*Version ([^,]*)`)
var publicPattern = rx(`[Pp]ublic [Dd]omain`)
var urlPattern = rx(`(https?://[-a-zA-Z0-9/.]*)`)
var filePattern = rx(`(?i)SEE LICENSE IN ([^\r\n\x{2028}\x{2029}]*)`)

func Classify(v jsvalue.Value) (jsvalue.Value, error) {
	if v.Kind == jsvalue.StringKind {
		if _, err := spdx.Parse(v.Text); err == nil {
			return v, nil
		}
	}
	if !jsvalue.Truthy(v) {
		return jsvalue.String("Undefined"), nil
	}
	if v.Kind != jsvalue.StringKind {
		return jsvalue.Value{}, TypeFailure("str.replace is not a function")
	}
	s := strings.Replace(v.Text, "\n", "", 1)
	for _, r := range classificationRules {
		if r.pattern.MatchString(s) {
			return jsvalue.String(r.result), nil
		}
	}
	for _, p := range []struct {
		r      *regexp.Regexp
		prefix string
	}{{gplPattern, "GPL-"}, {lgplPattern, "LGPL-"}} {
		if m := p.r.FindStringSubmatch(s); m != nil {
			version := m[1]
			if len(version) == 1 {
				version += ".0"
			}
			return jsvalue.String(p.prefix + version + "*"), nil
		}
	}
	if publicPattern.MatchString(s) {
		return jsvalue.String("Public Domain"), nil
	}
	for _, r := range []*regexp.Regexp{urlPattern, filePattern} {
		if m := r.FindStringSubmatch(s); m != nil {
			return jsvalue.String("Custom: " + m[1]), nil
		}
	}
	return jsvalue.Null(), nil
}
