//go:build !windows

package tailnet

import (
	"context"
	"errors"
)

// serviceCommand is for Windows hosts.
func serviceCommand() string { return "" }

// Remove is for Windows hosts.
func Remove(context.Context) error { return errors.ErrUnsupported }
