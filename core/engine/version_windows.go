package engine

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Installed names the engine that cfg belongs to, such as "Vibepollo", and its
// version. Both come from its program file and are empty if that has none.
func Installed(cfg Config) (name, version string) {
	if cfg.Path == "" {
		return "", ""
	}
	return programInfo(cfg.Program())
}

// programInfo reads the product name and version that a program file shows in
// its properties. The numeric version beside them is another one: Vibepollo
// counts its builds in it, so that 2.18.9 is 2.18.999 there.
func programInfo(file string) (name, version string) {
	size, err := windows.GetFileVersionInfoSize(file, nil)
	if err != nil || size == 0 {
		return "", ""
	}
	info := make([]byte, size)
	block := unsafe.Pointer(&info[0])
	if err := windows.GetFileVersionInfo(file, 0, size, block); err != nil {
		return "", ""
	}
	// The texts are filed under the language of the first translation.
	var lang *[2]uint16
	var n uint32
	if err := windows.VerQueryValue(block, `\VarFileInfo\Translation`, unsafe.Pointer(&lang), &n); err != nil || n < 4 {
		return "", ""
	}
	text := func(key string) string {
		var value *uint16
		path := fmt.Sprintf(`\StringFileInfo\%04x%04x\%s`, lang[0], lang[1], key)
		if err := windows.VerQueryValue(block, path, unsafe.Pointer(&value), &n); err != nil || n == 0 {
			return ""
		}
		return windows.UTF16PtrToString(value)
	}
	return text("ProductName"), text("ProductVersion")
}
