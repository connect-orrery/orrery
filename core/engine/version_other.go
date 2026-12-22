//go:build !windows

package engine

// Installed is for Windows hosts.
func Installed(Config) (name, version string) { return "", "" }

func serviceDirs() []string { return nil }
