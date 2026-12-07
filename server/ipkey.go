package main

import "net"

// clientKey returns the address used to group a client for per-IP limits
// (rate limits, transfer slots and bandwidth budgets).
//
// IPv4 clients are keyed by their address. IPv6 clients are keyed by their /64
// prefix: a single device normally owns a whole /64 and rotates addresses
// within it for privacy, so keying on the full address would let one device
// get a fresh budget every time it changes address.
func clientKey(ip string) string {
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return ip
	}
	if v4 := parsed.To4(); v4 != nil {
		return v4.String()
	}
	return parsed.Mask(net.CIDRMask(64, 128)).String() + "/64"
}
