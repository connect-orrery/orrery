package engine

import (
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// serviceDirs returns the folders of the engines that Windows has a service for.
// An owner can install an engine anywhere.
func serviceDirs() []string {
	var dirs []string
	for _, name := range ServiceNames {
		key, err := registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Services\`+name, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		command, _, err := key.GetStringValue("ImagePath")
		key.Close()
		if dir := serviceDir(command); err == nil && dir != "" {
			dirs = append(dirs, dir)
		}
	}
	return dirs
}

// serviceDir returns the engine's folder from the command of its service, which
// runs a program in the folder tools below it.
func serviceDir(command string) string {
	end := strings.Index(strings.ToLower(command), ".exe")
	if end < 0 {
		return ""
	}
	program := strings.TrimPrefix(command[:end], `"`)
	if !filepath.IsAbs(program) {
		return ""
	}
	return filepath.Dir(filepath.Dir(program))
}
