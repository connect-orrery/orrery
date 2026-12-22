package server

import (
	"net/netip"
	"unsafe"

	"golang.org/x/sys/windows"
)

// networks lists the networks that this PC is on.
func networks() []network {
	const flags = windows.GAA_FLAG_INCLUDE_GATEWAYS | windows.GAA_FLAG_SKIP_ANYCAST | windows.GAA_FLAG_SKIP_MULTICAST | windows.GAA_FLAG_SKIP_DNS_SERVER
	// Adapters may appear between two calls, so ask again with more room.
	buf := make([]byte, 16<<10)
	for range 4 {
		size := uint32(len(buf))
		first := (*windows.IpAdapterAddresses)(unsafe.Pointer(&buf[0]))
		err := windows.GetAdaptersAddresses(windows.AF_INET, flags, 0, first, &size)
		if err == windows.ERROR_BUFFER_OVERFLOW {
			buf = make([]byte, size+4<<10)
			continue
		}
		if err != nil {
			return nil
		}
		var out []network
		for a := first; a != nil; a = a.Next {
			if a.OperStatus != windows.IfOperStatusUp {
				continue
			}
			for u := a.FirstUnicastAddress; u != nil; u = u.Next {
				if ip, ok := netip.AddrFromSlice(u.Address.IP()); ok {
					out = append(out, network{
						Address: ip.Unmap(),
						Tunnel:  a.IfType != windows.IF_TYPE_ETHERNET_CSMACD && a.IfType != windows.IF_TYPE_IEEE80211,
						Router:  a.FirstGatewayAddress != nil,
						Metric:  a.Ipv4Metric,
					})
				}
			}
		}
		return out
	}
	return nil
}
