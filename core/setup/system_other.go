//go:build !windows

package setup

// Elevated is always false: setup only runs on Windows hosts.
func (OS) Elevated() bool { return false }

// LeavePath is for Windows hosts.
func (OS) LeavePath(...string) error { return nil }

func consoleText(out []byte) string { return string(out) }
