package argv

func ParserDebugEnabled(env map[string]string) bool {
	return env["DEBUG_NOPT"] != "" || env["NOPT_DEBUG"] != ""
}
