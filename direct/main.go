// Orrery-direct lets phones reach the streaming engine from outside over
// WireGuard, for those whose app store has no Tailscale. Orrery starts it and
// tells it on its standard input what to do, one Config per line. It answers with
// a Status per line, and ends when Orrery does.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"reflect"
	"time"

	"rsc.io/qr"
)

// Status is how the line is doing.
type Status struct {
	Way
	// Seen is when each phone, by its public key, last connected from outside.
	Seen  map[string]time.Time `json:"seen,omitempty"`
	Error string               `json:"error,omitempty"`
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "qr" {
		if err := draw(os.Stdin, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	run(read(os.Stdin), FindRouter, json.NewEncoder(os.Stdout).Encode)
}

// order is what Orrery wants. Its context ends when Orrery wants something else,
// which must not wait for a slow router.
type order struct {
	Config
	ctx context.Context
}

// read returns the orders in a stream of Configs, until that ends.
func read(from io.Reader) <-chan order {
	orders := make(chan order)
	go func() {
		defer close(orders)
		cancel := func() {}
		for in := json.NewDecoder(from); ; {
			var next order
			err := in.Decode(&next.Config)
			cancel()
			if err != nil {
				return
			}
			next.ctx, cancel = context.WithCancel(context.Background())
			orders <- next
		}
	}()
	return orders
}

// draw writes the QR code of a text as rows of zeros and ones.
func draw(in io.Reader, out io.Writer) error {
	text, err := io.ReadAll(io.LimitReader(in, 1024))
	if err != nil {
		return err
	}
	code, err := qr.Encode(string(text), qr.L)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(out)
	for y := range code.Size {
		for x := range code.Size {
			if code.Black(x, y) {
				w.WriteByte('1')
			} else {
				w.WriteByte('0')
			}
		}
		w.WriteByte('\n')
	}
	return w.Flush()
}

// run keeps the line as the newest order wants it until they end.
func run(orders <-chan order, find func(context.Context) *Router, tell func(any) error) {
	var (
		now     order
		line    *Line
		router  *Router
		status  Status
		told    *Status
		renewed time.Time
	)
	stop := func() {
		if line != nil {
			line.Close()
			line = nil
		}
		if router != nil {
			router.Close()
			router = nil
		}
	}
	defer stop()
	// soon asks the router again in a minute, when the internet may be back.
	soon := func() { renewed = wall().Add(time.Minute - renewal) }
	start := func() {
		stop()
		status, told, renewed = Status{}, nil, wall()
		router = find(now.ctx)
		way, err := router.Open(now.ctx, now.V4, now.V6, now.Port)
		if err == nil {
			status.Way = way
			line, err = Open(now.Config, &bind{address: way.Inside})
		}
		if err != nil {
			status.Error = err.Error()
			soon()
		}
	}
	// renew asks the router again. Whoever streams stays connected, unless this PC
	// has another address.
	renew := func() {
		renewed = wall()
		way, err := router.Open(now.ctx, now.V4, now.V6, now.Port)
		if err != nil || way != status.Way {
			// It may have started again, and be found at another place.
			found := find(now.ctx)
			router.mappers, router.firewalls = found.mappers, found.firewalls
			way, err = router.Open(now.ctx, now.V4, now.V6, now.Port)
		}
		switch {
		case err != nil:
			soon()
		case way.Inside != status.Inside:
			start()
		default:
			status.Way = way
		}
	}
	look := time.NewTicker(2 * time.Second)
	defer look.Stop()
	for {
		select {
		case next, ok := <-orders:
			if !ok {
				return
			}
			same := line != nil && reflect.DeepEqual(next.withoutPeers(), now.withoutPeers())
			now = next
			if !same {
				start()
				break
			}
			status.Error = ""
			if err := line.SetPeers(now.Peers, now.Pages); err != nil {
				status.Error = err.Error()
			}
			renewed = time.Time{} // a new phone is about to try the port
			told = nil            // Orrery waits for an answer
		case <-look.C:
			switch {
			case now.ctx == nil:
				continue
			case wall().Sub(renewed) < renewal:
			case line == nil:
				start()
			default:
				renew()
			}
		}
		if now.ctx.Err() != nil {
			continue // the next order is there
		}
		if line != nil {
			status.Seen, _ = line.Seen(status.Outside.Addr())
		}
		if told == nil || !reflect.DeepEqual(status, *told) {
			if tell(status) != nil {
				return
			}
			was := status
			told = &was
		}
	}
}

// wall is the time on the clock, which also goes on while this PC sleeps.
func wall() time.Time { return time.Now().Round(0) }
