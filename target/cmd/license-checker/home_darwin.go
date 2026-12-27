package main

import (
	"os/user"
	"strconv"
)

func nativeHome(env map[string]string, euid int, lookup func(string) (*user.User, error)) (string, error) {
	if home := env["HOME"]; home != "" {
		return home, nil
	}
	u, err := lookup(strconv.Itoa(euid))
	if err != nil {
		return "", err
	}
	return u.HomeDir, nil
}
