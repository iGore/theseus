package policy

type Lists struct {
	Fail  []string
	Allow []string
}

func Prepare(failOn, onlyAllow string) Lists {
	l := Lists{Fail: []string{}, Allow: []string{}}
	if failOn != "" {
		l.Fail = SplitTokens(failOn)
	} else if onlyAllow != "" {
		l.Allow = SplitTokens(onlyAllow)
	}
	return l
}
