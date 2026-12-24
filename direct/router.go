package main

import (
	"context"
	"errors"
	"net/netip"
	"sync"
	"time"

	"github.com/huin/goupnp/dcps/internetgateway2"
	"github.com/huin/goupnp/soap"
)

const (
	// lease is how long the router keeps the port open after the last time it was
	// asked, so that it also closes behind a PC that is suddenly gone.
	lease = time.Hour
	udp   = 17
	name  = "Orrery"
)

// renewal is how often it is asked. A router that starts again forgets the port,
// and nobody gets in until then.
var renewal = 5 * time.Minute

// errNoWay is one that Orrery knows.
var errNoWay = errors.New("no way")

// mapper is a router that shares one IPv4 address.
type mapper interface {
	GetExternalIPAddressCtx(ctx context.Context) (string, error)
	AddPortMappingCtx(ctx context.Context, remote string, outside uint16, protocol string, inside uint16, client string, on bool, name string, seconds uint32) error
	DeletePortMappingCtx(ctx context.Context, remote string, outside uint16, protocol string) error
}

// firewall is a router that lets IPv6 through.
type firewall interface {
	AddPinholeCtx(ctx context.Context, remote string, from uint16, client string, port, protocol uint16, seconds uint32) (uint16, error)
	DeletePinholeCtx(ctx context.Context, id uint16) error
}

// Router is what stands between this PC and the internet.
type Router struct {
	mappers   []mapper
	firewalls []firewall
	// opened is what lets phones through now, and close takes it back.
	opened string
	close  func(context.Context)
}

// FindRouter asks the home network who its routers are.
func FindRouter(ctx context.Context) *Router {
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	r, mu, all := &Router{}, sync.Mutex{}, sync.WaitGroup{}
	all.Go(func() {
		found, _, _ := internetgateway2.NewWANIPConnection1ClientsCtx(ctx)
		mu.Lock()
		defer mu.Unlock()
		for _, c := range found {
			r.mappers = append(r.mappers, c)
		}
	})
	all.Go(func() {
		found, _, _ := internetgateway2.NewWANIPConnection2ClientsCtx(ctx)
		mu.Lock()
		defer mu.Unlock()
		for _, c := range found {
			r.mappers = append(r.mappers, c)
		}
	})
	all.Go(func() {
		found, _, _ := internetgateway2.NewWANPPPConnection1ClientsCtx(ctx)
		mu.Lock()
		defer mu.Unlock()
		for _, c := range found {
			r.mappers = append(r.mappers, c)
		}
	})
	all.Go(func() {
		found, _, _ := internetgateway2.NewWANIPv6FirewallControl1ClientsCtx(ctx)
		mu.Lock()
		defer mu.Unlock()
		for _, c := range found {
			r.firewalls = append(r.firewalls, c)
		}
	})
	all.Wait()
	return r
}

// Way is how phones reach this PC from outside.
type Way struct {
	// Inside is the address of this PC to listen on.
	Inside netip.Addr `json:"-"`
	// Outside is what phones connect to.
	Outside netip.AddrPort `json:"outside,omitzero"`
	// Open means that the router said that it lets them through. Otherwise it may
	// still do so.
	Open bool `json:"open"`
}

// Open asks for a way to port on one of this PC's addresses, of which either may
// be missing. IPv4 comes first because every phone has it. Asking again keeps the
// way open.
func (r *Router) Open(ctx context.Context, v4, v6 netip.Addr, port uint16) (Way, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if public(v4) { // there is no router
		return Way{Inside: v4, Outside: netip.AddrPortFrom(v4, port), Open: true}, nil
	}
	var closed Way
	if v4.IsValid() {
		for _, m := range r.mappers {
			text, err := m.GetExternalIPAddressCtx(ctx)
			outside, _ := netip.ParseAddr(text)
			// Many providers share one address between homes. Nobody gets through that.
			if err != nil || !public(outside) {
				continue
			}
			way := Way{Inside: v4, Outside: netip.AddrPortFrom(outside, port)}
			open := func(seconds uint32) error {
				return m.AddPortMappingCtx(ctx, "", port, "UDP", port, v4.String(), true, name, seconds)
			}
			err = open(uint32(lease.Seconds()))
			var fault *soap.SOAPFaultError
			if errors.As(err, &fault) && fault.Detail.UPnPError.Errorcode == 725 {
				err = open(0) // this router only knows ports that stay open until Close
			}
			if err == nil || ctx.Err() != nil { // it may have heard the question
				r.keep(ctx, "IPv4", func(ctx context.Context) { m.DeletePortMappingCtx(ctx, "", port, "UDP") })
			}
			if err != nil {
				closed = way
				continue
			}
			way.Open = true
			return way, nil
		}
	}
	if public(v6) {
		way := Way{Inside: v6, Outside: netip.AddrPortFrom(v6, port)}
		for _, f := range r.firewalls {
			if id, err := f.AddPinholeCtx(ctx, "", 0, v6.String(), port, udp, uint32(lease.Seconds())); err == nil {
				r.keep(ctx, "IPv6", func(ctx context.Context) { f.DeletePinholeCtx(ctx, id) })
				way.Open = true
				return way, nil
			}
		}
		if !closed.Outside.IsValid() {
			closed = way
		}
	}
	if !closed.Outside.IsValid() {
		return Way{}, errNoWay
	}
	return closed, nil
}

// keep remembers how to take back what is open now, which is one way at a time.
func (r *Router) keep(ctx context.Context, opened string, close func(context.Context)) {
	if r.close != nil && r.opened != opened {
		r.close(ctx)
	}
	r.opened, r.close = opened, close
}

// Close takes back what Open got.
func (r *Router) Close() {
	if r.close == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	r.close(ctx)
	r.close = nil
}

// shared are the addresses that providers use between them and their customers.
var shared = netip.MustParsePrefix("100.64.0.0/10")

func public(a netip.Addr) bool {
	return a.IsValid() && a.IsGlobalUnicast() && !a.IsPrivate() && !shared.Contains(a)
}
