package main

import "golang.org/x/sys/windows"

// A stream must not wait for the game that it shows.
func init() {
	windows.SetPriorityClass(windows.CurrentProcess(), windows.ABOVE_NORMAL_PRIORITY_CLASS)
}
