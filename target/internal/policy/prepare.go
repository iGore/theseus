package policy

import "theseus/license-checker/internal/jsvalue"

type Prepared struct{ Allow, Deny []string }

func Prepare(onlyAllow, failOn jsvalue.Value) (Prepared, error) {
	p := Prepared{Allow: []string{}, Deny: []string{}}
	v := jsvalue.Undefined
	deny := false
	if jsvalue.Truthy(onlyAllow) {
		v = onlyAllow
	}
	if jsvalue.Truthy(failOn) {
		v = failOn
		deny = true
	}
	if v.Kind == jsvalue.UndefinedKind {
		return p, nil
	}
	tokens, err := SplitPolicyTokens(v)
	if err != nil {
		return p, err
	}
	if deny {
		p.Deny = tokens
	} else {
		p.Allow = tokens
	}
	return p, nil
}
