package doctor

import (
	"fmt"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// hostFacts are the version of Windows and the graphics cards with their
// drivers, which most problems with streaming depend on.
func hostFacts() [][2]string {
	text := func(k registry.Key, name string) string {
		v, _, _ := k.GetStringValue(name)
		return strings.TrimSpace(v)
	}
	var facts [][2]string
	if k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows NT\CurrentVersion`, registry.QUERY_VALUE); err == nil {
		revision, _, _ := k.GetIntegerValue("UBR")
		facts = append(facts, [2]string{"Windows", fmt.Sprintf("%s %s, build %s.%d", text(k, "EditionID"), text(k, "DisplayVersion"), text(k, "CurrentBuild"), revision)})
		k.Close()
	}
	const displays = `SYSTEM\CurrentControlSet\Control\Class\{4d36e968-e325-11ce-bfc1-08002be10318}`
	for i := range 16 {
		k, err := registry.OpenKey(registry.LOCAL_MACHINE, fmt.Sprintf(`%s\%04d`, displays, i), registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		if name := text(k, "DriverDesc"); name != "" {
			facts = append(facts, [2]string{"Graphics", name + ", driver " + text(k, "DriverVersion")})
		}
		k.Close()
	}
	return facts
}
