// The end of a direct WireGuard connection, for phones whose app store has no
// Tailscale. installer/build.sh builds it.
module github.com/connect-orrery/orrery/direct

go 1.27.5

require (
	github.com/huin/goupnp v1.3.0
	golang.zx2c4.com/wireguard v0.0.0-20261024220952-b3bc704ef0ee
	rsc.io/qr v0.2.0
)

require (
	github.com/google/btree v1.1.2 // indirect
	golang.org/x/crypto v0.62.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sync v0.8.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/time v0.7.0 // indirect
	golang.zx2c4.com/wintun v0.0.0-20230126152724-0fa3db229ce2 // indirect
	gvisor.dev/gvisor v0.0.0-20250503011706-39ed1f5ac29c // indirect
)
