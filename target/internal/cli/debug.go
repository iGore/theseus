package cli

func DebugEnabled(env map[string]string) bool {
	return env["DEBUG_NOPT"] != "" || env["NOPT_DEBUG"] != ""
}
