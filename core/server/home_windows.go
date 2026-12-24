package server

import (
	"net/netip"
	"unsafe"

	"golang.org/x/sys/windows"
)

// flagIPv6 is IP_ADAPTER_IPV6_ENABLED.
const flagIPv6 = 0x100

// networks lists the networks that this PC is on.
func networks() []network {
	const flags = windows.GAA_FLAG_INCLUDE_GATEWAYS | windows.GAA_FLAG_SKIP_ANYCAST | windows.GAA_FLAG_SKIP_MULTICAST | windows.GAA_FLAG_SKIP_DNS_SERVER
	// Adapters may appear between two calls, so ask again with more room.
	buf := make([]byte, 16<<10)
	for range 4 {
		size := uint32(len(buf))
		first := (*windows.IpAdapterAddresses)(unsafe.Pointer(&buf[0]))
		err := windows.GetAdaptersAddresses(windows.AF_UNSPEC, flags, 0, first, &size)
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
			var router netip.Addr
			for g := a.FirstGatewayAddress; g != nil && !router.IsValid(); g = g.Next {
				router, _ = netip.AddrFromSlice(g.Address.IP().To4())
			}
			var v6 netip.Addr
			for u := a.FirstUnicastAddress; u != nil; u = u.Next {
				ip, _ := netip.AddrFromSlice(u.Address.IP())
				// Windows makes further addresses for browsing, each for a day.
				if ip.Is6() && !ip.Is4In6() && ip.IsGlobalUnicast() && !ip.IsPrivate() && u.SuffixOrigin != windows.IpSuffixOriginRandom && u.DadState == windows.IpDadStatePreferred {
					v6 = ip
				}
			}
			for u := a.FirstUnicastAddress; u != nil; u = u.Next {
				if ip, ok := netip.AddrFromSlice(u.Address.IP()); ok && ip.Unmap().Is4() {
					out = append(out, network{
						Address: ip.Unmap(),
						V6:      v6,
						V6Off:   a.Flags&flagIPv6 == 0,
						Tunnel:  a.IfType != windows.IF_TYPE_ETHERNET_CSMACD && a.IfType != windows.IF_TYPE_IEEE80211,
						Router:  router,
						Metric:  a.Ipv4Metric,
					})
				}
			}
		}
		return out
	}
	return nil
}
