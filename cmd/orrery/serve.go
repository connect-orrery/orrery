package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/connect-orrery/orrery/addons"
	"github.com/connect-orrery/orrery/core/server"
	"github.com/connect-orrery/orrery/core/state"
	"github.com/connect-orrery/orrery/core/tailnet"
)

// owners loads the saved owners and adds the user this host is signed in as.
func owners(ts tailnet.Status) []string {
	st, _ := state.Open()
	return server.Owners(st, ts)
}

func runServe(ctx context.Context, _ []string, out output) int {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt)
	defer stop()
	exe, err := os.Executable()
	if err != nil {
		return out.fail(err)
	}
	installed, err := addons.Installed(exe)
	if err != nil {
		return out.fail(err)
	}
	logger := log.New(out.stderr, "orrery: ", log.LstdFlags)
	if err := server.RunHost(ctx, logger, version, nil, &server.Addons{Program: exe, Installed: installed, CheckAddress: addons.CheckAddress, CheckDevice: addons.CheckDevice}, nil); err != nil {
		return out.fail(err)
	}
	return 0
}

// runHook reports a session event from the engine's prep command to the
// service. It always exits 0 so it can never hold up a stream.
func runHook(ctx context.Context, fs *flag.FlagSet, args []string, out output) int {
	pos, err := parse(fs, args)
	if err != nil || len(pos) != 1 {
		fmt.Fprintln(out.stderr, "orrery: hook needs one event: session-start or session-end")
		return 0
	}
	event := server.Event{Type: strings.Replace(pos[0], "-", ".", 1), Env: map[string]string{}}
	for _, kv := range os.Environ() {
		k, v, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(k, "SUNSHINE_") || strings.HasPrefix(k, "APOLLO_") {
			event.Env[k] = v
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := server.Call(ctx, http.MethodPost, "/v1/events", event, nil); err != nil {
		fmt.Fprintln(out.stderr, "orrery: hook:", err)
	}
	return 0
}
