package tailnet

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/windows/registry"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"

	"github.com/connect-orrery/orrery/core/proc"
)

// serviceCommand is what Windows starts for Tailscale's service, or empty.
func serviceCommand() string {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Services\`+Service, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer key.Close()
	command, _, _ := key.GetStringValue("ImagePath")
	return command
}

// removeDriver makes Tailscale's service take its network adapter and the driver
// of that away, and end.
const removeDriver = svc.Cmd(128)

// Remove signs the built-in Tailscale out and takes it away, with the firewall
// rules and the data that it made. It needs administrator rights.
func Remove(ctx context.Context) error {
	// Otherwise it stays in the owner's list of machines. Without a network it has
	// to stay there.
	signOut, cancel := context.WithTimeout(ctx, 15*time.Second)
	run(signOut, "logout")
	cancel()
	stop()
	err := proc.Command(ctx, BuiltIn(), "uninstall-system-daemon").Run()
	for _, rule := range []string{"Tailscale-In", "Tailscale-Process"} {
		proc.Command(ctx, "netsh", "advfirewall", "firewall", "delete", "rule", "name="+rule).Run()
	}
	return errors.Join(err, os.RemoveAll(filepath.Join(os.Getenv("ProgramData"), "Tailscale")))
}

// stop ends the service and waits for that.
func stop() {
	m, err := mgr.Connect()
	if err != nil {
		return
	}
	defer m.Disconnect()
	s, err := m.OpenService(Service)
	if err != nil {
		return
	}
	defer s.Close()
	s.Control(removeDriver)
	for range 60 {
		if status, err := s.Query(); err != nil || status.State == svc.Stopped {
			return
		}
		time.Sleep(500 * time.Millisecond)
	}
}
