//go:build !windows

package server

import "time"

func holdAwake(bool) {}

func onMains() bool { return true }

func lastInput() time.Time { return time.Time{} }
