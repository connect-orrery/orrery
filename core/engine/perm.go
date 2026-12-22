package engine

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Perm is the engine's per-client permission mask.
type Perm uint32

// Permission bits, grouped by the engine into input, operation and action
// bytes.
const (
	PermController    Perm = 1 << 8
	PermTouch         Perm = 1 << 9
	PermPen           Perm = 1 << 10
	PermMouse         Perm = 1 << 11
	PermKeyboard      Perm = 1 << 12
	PermClipboardSet  Perm = 1 << 16
	PermClipboardRead Perm = 1 << 17
	PermFileUpload    Perm = 1 << 18
	PermFileDownload  Perm = 1 << 19
	PermServerCommand Perm = 1 << 20
	PermList          Perm = 1 << 24
	PermView          Perm = 1 << 25
	PermLaunch        Perm = 1 << 26
)

// Roles maps each client role to the permissions it is granted at pairing.
// Moonlight on phones sends taps as mouse input, so mobile includes the mouse.
// Every role can launch, because a device needs that to open the desktop.
var Roles = map[string]Perm{
	"tv":      PermController | PermList | PermView | PermLaunch,
	"pc":      PermController | PermTouch | PermMouse | PermKeyboard | PermList | PermView | PermLaunch,
	"monitor": PermList | PermView | PermLaunch,
	"mobile":  PermTouch | PermMouse | PermList | PermView | PermLaunch,
}

// RolePerm returns the permissions for a role name.
func RolePerm(role string) (Perm, error) {
	p, ok := Roles[role]
	if !ok {
		return 0, fmt.Errorf("unknown role %q (want one of %s)", role, strings.Join(RoleNames(), ", "))
	}
	return p, nil
}

// RoleNames lists the known roles in a stable order.
func RoleNames() []string { return slices.Sorted(maps.Keys(Roles)) }

var permNames = []struct {
	bit  Perm
	name string
}{
	{PermController, "controller"}, {PermTouch, "touch"}, {PermPen, "pen"},
	{PermMouse, "mouse"}, {PermKeyboard, "keyboard"},
	{PermClipboardSet, "clipboard-set"}, {PermClipboardRead, "clipboard-read"},
	{PermFileUpload, "file-upload"}, {PermFileDownload, "file-download"},
	{PermServerCommand, "server-command"},
	{PermList, "list"}, {PermView, "view"}, {PermLaunch, "launch"},
}

// String lists the granted permissions by name.
func (p Perm) String() string {
	var names []string
	for _, n := range permNames {
		if p&n.bit != 0 {
			names = append(names, n.name)
		}
	}
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, ",")
}

// RoleOf names the role whose permissions equal p, or returns "" when p
// matches no role. Touch counts as granted with the mouse, which can do the
// same, so a computer paired without it still has its role.
func RoleOf(p Perm) string {
	if p&PermMouse != 0 {
		p |= PermTouch
	}
	for _, name := range RoleNames() {
		if Roles[name] == p {
			return name
		}
	}
	return ""
}
