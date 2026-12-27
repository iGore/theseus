package policy

import "theseus/license-checker/internal/jsvalue"

func DenyDiagnostic(licenses jsvalue.Value) string {
	return "Found license defined by the --failOn flag: \"" + jsvalue.ToString(licenses) + "\". Exiting.\n"
}
func AllowDiagnostic(id string, licenses jsvalue.Value) string {
	return "Package \"" + id + "\" is licensed under \"" + jsvalue.ToString(licenses) + "\" which is not permitted by the --onlyAllow flag. Exiting.\n"
}
func ConflictDiagnostic() string {
	return "--failOn and --onlyAllow can not be used at the same time. Choose one or the other.\n"
}
func CommaWarning(flag string) string {
	return "Warning: As of v17 the --" + flag + " argument takes semicolons as delimeters instead of commas (some license names can contain commas)\n"
}
