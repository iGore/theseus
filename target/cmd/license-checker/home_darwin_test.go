package main

import (
	"errors"
	"os/user"
	"testing"
)

func TestNativeHome(t *testing.T) {
	t.Setenv("HOME", "/Users/environment")
	home, err := nativeHome(nil, 501, func(id string) (*user.User, error) {
		if id != "501" {
			t.Fatalf("id %q", id)
		}
		return &user.User{HomeDir: "/Users/native"}, nil
	})
	if err != nil || home != "/Users/native" {
		t.Fatalf("%q %v", home, err)
	}
	home, err = nativeHome(nil, 501, func(string) (*user.User, error) { return nil, errors.New("no account") })
	if home != "" || err == nil || err.Error() != "no account" {
		t.Fatalf("%q %v", home, err)
	}
}

func TestNativeHomeEnvironmentPrecedence(t *testing.T) {
	calls := 0
	lookup := func(id string) (*user.User, error) {
		calls++
		if id != "501" {
			t.Fatalf("id %q", id)
		}
		return &user.User{HomeDir: "/Users/native"}, nil
	}
	h, err := nativeHome(map[string]string{"HOME": "/Users/environment"}, 501, func(string) (*user.User, error) { calls++; return nil, errors.New("must not be called") })
	if h != "/Users/environment" || err != nil || calls != 0 {
		t.Fatalf("%q %v calls=%d", h, err, calls)
	}
	for _, env := range []map[string]string{{}, {"HOME": ""}} {
		h, err = nativeHome(env, 501, lookup)
		if h != "/Users/native" || err != nil {
			t.Fatalf("%q %v", h, err)
		}
	}
	h, err = nativeHome(map[string]string{"LOGNAME": "alice", "USER": "bob"}, 501, func(string) (*user.User, error) { return nil, errors.New("no account") })
	if h != "" || err == nil || err.Error() != "no account" {
		t.Fatalf("%q %v", h, err)
	}
}
