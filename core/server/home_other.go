//go:build !windows

package server

// networks is for Windows hosts.
func networks() []network { return nil }
