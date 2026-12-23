//go:build !windows

package setup

// Elevated is always false: setup only runs on Windows hosts.
func (OS) Elevated() bool { return false }

// LeavePath is for Windows hosts.
func (OS) LeavePath(...string) error { return nil }

// SetHidden is for Windows hosts.
func (OS) SetHidden(string, bool) error { return nil }

func isHidden(string) bool { return false }

func engineLink() string { return "" }

func consoleText(out []byte) string { return string(out) }
