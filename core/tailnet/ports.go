package tailnet

import (
	"fmt"
	"slices"
	"strings"
)

// ClosedPorts lists every port of the host but those of the panel and the given
// ones of the engine, the way Windows' firewall takes it.
func ClosedPorts(engineTCP, engineUDP []uint16) (tcp, udp string) {
	open := append([]uint16{RedirectPort}, engineTCP...)
	for _, port := range PanelPorts {
		open = append(open, uint16(port))
	}
	return allBut(open), allBut(engineUDP)
}

func allBut(open []uint16) string {
	slices.Sort(open)
	var closed []string
	from := 1
	for _, port := range open {
		if last := int(port) - 1; from < last {
			closed = append(closed, fmt.Sprintf("%d-%d", from, last))
		} else if from == last {
			closed = append(closed, fmt.Sprint(from))
		}
		from = int(port) + 1
	}
	if from < 65536 {
		closed = append(closed, fmt.Sprintf("%d-65535", from))
	}
	return strings.Join(closed, ",")
}
