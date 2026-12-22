//go:build !windows

package update

// systemProxy is for Windows hosts.
func systemProxy(string) string { return "" }
