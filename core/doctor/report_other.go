//go:build !windows

package doctor

import "runtime"

func hostFacts() [][2]string { return [][2]string{{"System", runtime.GOOS + " " + runtime.GOARCH}} }
