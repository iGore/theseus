package policy

import (
	"strings"
	"theseus/license-checker/internal/jsvalue"
)

func (p *Policy) Preflight(failOn, onlyAllow jsvalue.Value) *Rejection {
	if jsvalue.Truthy(failOn) && jsvalue.Truthy(onlyAllow) {
		p.console.Error(strings.TrimSuffix(ConflictDiagnostic(), "\n"))
		return &Rejection{Status: 1, Diagnostic: ConflictDiagnostic()}
	}
	flag := ""
	v := jsvalue.Undefined
	if jsvalue.Truthy(failOn) {
		flag = "failOn"
		v = failOn
	} else if jsvalue.Truthy(onlyAllow) {
		flag = "onlyAllow"
		v = onlyAllow
	}
	if v.Kind == jsvalue.String && strings.Contains(v.Data.(string), ",") {
		p.console.Error(strings.TrimSuffix(CommaWarning(flag), "\n"))
	}
	return nil
}
