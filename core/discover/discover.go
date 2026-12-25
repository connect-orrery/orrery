// Package discover finds Android TVs on the home network by asking for their
// remote control service over multicast DNS (RFC 6762).
package discover

import (
	"context"
	"encoding/binary"
	"errors"
	"net"
	"net/netip"
	"slices"
	"strings"
	"time"
)

// Device is a TV that answered. Its name is the one its owner gave it and is
// untrusted text.
type Device struct {
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	Address string `json:"address"`
}

const (
	service = "_androidtvremote2._tcp.local"
	group   = "224.0.0.251:5353"
)

// AndroidTVs asks every home network this host is on and collects the answers
// until wait has passed.
func AndroidTVs(ctx context.Context, wait time.Duration) ([]Device, error) {
	to, err := net.ResolveUDPAddr("udp4", group)
	if err != nil {
		return nil, err
	}
	found := make(chan Device)
	var sockets []*net.UDPConn
	ask := func(conn *net.UDPConn, multicast bool) {
		conn.SetDeadline(time.Now().Add(wait))
		query := buildQuery(service, multicast)
		// Wi-Fi often drops a message that goes to everyone, so ask again.
		for i := range 3 {
			time.AfterFunc(time.Duration(i)*wait/4, func() { conn.WriteToUDP(query, to) })
		}
		sockets = append(sockets, conn)
	}
	joined := make(map[int]bool)
	for _, home := range homeAddresses() {
		// Binding to one address sends the question out of its network.
		if conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: home.ip.AsSlice()}); err == nil {
			defer conn.Close()
			ask(conn, false)
		}
		// Some TVs only answer a question that comes from port 5353.
		if joined[home.nic.Index] {
			continue
		}
		if conn, err := net.ListenMulticastUDP("udp4", home.nic, to); err == nil {
			defer conn.Close()
			joined[home.nic.Index] = true
			ask(conn, true)
		}
	}
	if len(sockets) == 0 {
		return nil, errors.New("this PC is not on a home network")
	}
	for _, conn := range sockets {
		go func() {
			buf := make([]byte, 9000)
			for {
				n, from, err := conn.ReadFromUDPAddrPort(buf)
				if err != nil {
					found <- Device{}
					return
				}
				addr := from.Addr().Unmap()
				if name, ok := instanceName(buf[:n], service); ok && addr.IsPrivate() {
					found <- Device{Name: name, Kind: "android-tv", Address: addr.String()}
				}
			}
		}()
	}
	devices := []Device{}
	for open := len(sockets); open > 0; {
		d := <-found
		if d == (Device{}) {
			open--
		} else if !slices.ContainsFunc(devices, func(o Device) bool { return o.Address == d.Address }) {
			devices = append(devices, d)
		}
	}
	slices.SortFunc(devices, func(a, b Device) int { return strings.Compare(a.Name, b.Name) })
	return devices, ctx.Err()
}

type homeAddress struct {
	nic *net.Interface
	ip  netip.Addr
}

// homeAddresses lists this host's private IPv4 addresses.
func homeAddresses() []homeAddress {
	var out []homeAddress
	interfaces, _ := net.Interfaces()
	for _, i := range interfaces {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagMulticast == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			if p, err := netip.ParsePrefix(a.String()); err == nil && p.Addr().Is4() && p.Addr().IsPrivate() {
				out = append(out, homeAddress{nic: &i, ip: p.Addr()})
			}
		}
	}
	return out
}

const (
	typePTR = 12
	classIN = 1
	// wantUnicast asks for answers to be sent to this socket alone.
	wantUnicast = 1 << 15
)

func buildQuery(name string, multicast bool) []byte {
	msg := []byte{0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0}
	for label := range strings.SplitSeq(name, ".") {
		msg = append(append(msg, byte(len(label))), label...)
	}
	msg = append(msg, 0)
	msg = binary.BigEndian.AppendUint16(msg, typePTR)
	class := uint16(classIN)
	if !multicast {
		class |= wantUnicast
	}
	return binary.BigEndian.AppendUint16(msg, class)
}

// instanceName returns the name of the first instance of service in a DNS
// answer, such as "Living room TV". A question from another device can list
// answers that it already knows, which say nothing about that device.
func instanceName(msg []byte, service string) (string, bool) {
	if len(msg) < 12 || msg[2]&0x80 == 0 {
		return "", false
	}
	questions := int(binary.BigEndian.Uint16(msg[4:]))
	answers := int(binary.BigEndian.Uint16(msg[6:]))
	at := 12
	for range questions {
		_, next, ok := readName(msg, at)
		if !ok {
			return "", false
		}
		at = next + 4
	}
	for range answers {
		owner, next, ok := readName(msg, at)
		if !ok || next+10 > len(msg) {
			return "", false
		}
		kind := binary.BigEndian.Uint16(msg[next:])
		data := next + 10
		at = data + int(binary.BigEndian.Uint16(msg[next+8:]))
		if at > len(msg) {
			return "", false
		}
		if kind != typePTR || !strings.EqualFold(strings.Join(owner, "."), service) {
			continue
		}
		if labels, _, ok := readName(msg, data); ok && len(labels) > 0 && labels[0] != "" {
			return labels[0], true
		}
	}
	return "", false
}

// readName reads the labels of the name at offset and returns the offset after
// it. Names may point to an earlier one to save space.
func readName(msg []byte, offset int) (labels []string, next int, ok bool) {
	next = -1
	for range 64 { // bounds a message whose pointers form a loop
		if offset >= len(msg) {
			return nil, 0, false
		}
		n := int(msg[offset])
		switch {
		case n == 0:
			if next < 0 {
				next = offset + 1
			}
			return labels, next, true
		case n&0xc0 == 0xc0:
			if offset+1 >= len(msg) {
				return nil, 0, false
			}
			if next < 0 {
				next = offset + 2
			}
			offset = (n&0x3f)<<8 | int(msg[offset+1])
		case n&0xc0 != 0 || offset+1+n > len(msg):
			return nil, 0, false
		default:
			labels = append(labels, string(msg[offset+1:offset+1+n]))
			offset += 1 + n
		}
	}
	return nil, 0, false
}
