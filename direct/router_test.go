package main

import (
	"context"
	"errors"
	"net/netip"
	"sync"
	"testing"

	"github.com/huin/goupnp/soap"
)

// gateway is a router. Its fields say what it does, and open is what it lets in.
type gateway struct {
	mu        sync.Mutex
	outside   string
	refuses   bool
	permanent bool
	open      map[string]uint32
}

func (g *gateway) set(change func()) {
	g.mu.Lock()
	defer g.mu.Unlock()
	change()
}

func (g *gateway) GetExternalIPAddressCtx(context.Context) (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.outside, nil
}

func (g *gateway) AddPortMappingCtx(_ context.Context, _ string, _ uint16, _ string, _ uint16, client string, _ bool, _ string, seconds uint32) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	fault := &soap.SOAPFaultError{}
	switch {
	case g.refuses:
		return errors.New("no")
	case g.permanent && seconds != 0:
		fault.Detail.UPnPError.Errorcode = 725
		return fault
	}
	g.open[client] = seconds
	return nil
}

func (g *gateway) DeletePortMappingCtx(context.Context, string, uint16, string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	clear(g.open)
	return nil
}

func (g *gateway) AddPinholeCtx(_ context.Context, _ string, _ uint16, client string, _, _ uint16, seconds uint32) (uint16, error) {
	if g.refuses {
		return 0, errors.New("no")
	}
	g.open[client] = seconds
	return 7, nil
}

func (g *gateway) DeletePinholeCtx(context.Context, uint16) error {
	clear(g.open)
	return nil
}

func TestRouter(t *testing.T) {
	const home, address, outside, provider = "192.168.7.5", "2001:db9::5", "198.51.7.1", "100.70.1.2"
	for name, c := range map[string]struct {
		v4, v6     string
		mapper     *gateway
		firewall   *gateway
		want       string
		open       bool
		letsInFor  uint32
		errorsWith error
	}{
		"IPv4 through the router":                {v4: home, v6: address, mapper: &gateway{outside: outside}, want: outside, open: true, letsInFor: 3600},
		"a router without an end to it":          {v4: home, mapper: &gateway{outside: outside, permanent: true}, want: outside, open: true},
		"IPv6 if the provider shares the IPv4":   {v4: home, v6: address, mapper: &gateway{outside: provider}, firewall: &gateway{}, want: address, open: true, letsInFor: 3600},
		"IPv6 if the router does not answer":     {v4: home, v6: address, want: address},
		"IPv6 before an IPv4 that is refused":    {v4: home, v6: address, mapper: &gateway{outside: outside, refuses: true}, firewall: &gateway{}, want: address, open: true, letsInFor: 3600},
		"an IPv4 that the owner has to open":     {v4: home, mapper: &gateway{outside: outside, refuses: true}, want: outside},
		"a PC that is on the internet itself":    {v4: outside, v6: address, mapper: &gateway{outside: outside}, want: outside, open: true},
		"no way with a shared address and no v6": {v4: home, mapper: &gateway{outside: provider}, errorsWith: errNoWay},
		"no way with a private IPv6":             {v4: home, v6: "fd00::5", errorsWith: errNoWay},
	} {
		t.Run(name, func(t *testing.T) {
			r := &Router{}
			for _, g := range []*gateway{c.mapper, c.firewall} {
				if g != nil {
					g.open = map[string]uint32{}
				}
			}
			if c.mapper != nil {
				r.mappers = []mapper{c.mapper}
			}
			if c.firewall != nil {
				r.firewalls = []firewall{c.firewall}
			}
			v4, _ := netip.ParseAddr(c.v4)
			v6, _ := netip.ParseAddr(c.v6)
			way, err := r.Open(t.Context(), v4, v6, 4000)
			if !errors.Is(err, c.errorsWith) || way.Open != c.open {
				t.Fatalf("got %+v, %v", way, err)
			}
			if err == nil && way.Outside.Addr().String() != c.want {
				t.Errorf("phones connect to %v", way.Outside)
			}
			let := map[string]uint32{}
			for _, g := range []*gateway{c.mapper, c.firewall} {
				if g != nil {
					for client, seconds := range g.open {
						let[client] = seconds
					}
				}
			}
			if seconds, open := let[way.Inside.String()]; open != (c.open && c.v4 != outside) || seconds != c.letsInFor || len(let) > 1 {
				t.Errorf("the router lets in %v", let)
			}
			r.Close()
			for _, g := range []*gateway{c.mapper, c.firewall} {
				if g != nil && len(g.open) != 0 {
					t.Error("the router stays open")
				}
			}
		})
	}
}
