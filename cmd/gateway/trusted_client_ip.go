package main

import (
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
)

// trustedProxyCIDRs holds the networks whose X-Forwarded-For header is believed.
// Parsed once; PRIVYCS_TRUSTED_PROXIES overrides the default as a comma-separated
// list of IPs or CIDRs, e.g. "127.0.0.1,::1,10.0.0.0/8".
var (
	trustedProxyOnce  sync.Once
	trustedProxyNets  []*net.IPNet
	defaultTrustedNet = "127.0.0.1/32,::1/128"
)

func loadTrustedProxies() {
	spec := os.Getenv("PRIVYCS_TRUSTED_PROXIES")
	if strings.TrimSpace(spec) == "" {
		spec = defaultTrustedNet
	}
	for _, part := range strings.Split(spec, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if !strings.Contains(part, "/") {
			// A bare address is a single host.
			if ip := net.ParseIP(part); ip != nil {
				bits := 32
				if ip.To4() == nil {
					bits = 128
				}
				part = part + "/" + itoaBits(bits)
			}
		}
		if _, n, err := net.ParseCIDR(part); err == nil {
			trustedProxyNets = append(trustedProxyNets, n)
		}
	}
}

func itoaBits(b int) string {
	if b == 32 {
		return "32"
	}
	return "128"
}

// peerIP returns r.RemoteAddr without the port.
//
// RemoteAddr is always "host:port" ("127.0.0.1:58038", "[::1]:58040"). Using it
// raw as a rate-limit key gives every TCP connection its own bucket, because
// the source port changes on each one -- which silently disables the limit for
// anything that reaches the port directly.
func peerIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		// Not in host:port form; use it as-is rather than losing the value.
		return strings.TrimSpace(r.RemoteAddr)
	}
	return strings.TrimSpace(host)
}

// isTrustedProxy reports whether an address may speak for someone else.
func isTrustedProxy(addr string) bool {
	trustedProxyOnce.Do(loadTrustedProxies)
	ip := net.ParseIP(addr)
	if ip == nil {
		return false
	}
	for _, n := range trustedProxyNets {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

// trustedClientIP returns the address to hold a caller responsible for.
//
// X-Forwarded-For is written by the client. Believing it unconditionally makes
// a rate-limit key that the caller picks: sending a different value per request
// yields a fresh bucket every time, so the limit never fires. Measured on this
// gateway before the fix -- 40 of 40 requests passed a 30/minute limit simply
// by varying the header.
//
// So the header is only honoured when the immediate peer is a trusted proxy.
// In this deployment that is nginx on 127.0.0.1, which is also the only address
// the gateway listens on, so real users are unaffected: their requests arrive
// from nginx and carry the header nginx set. A caller that reaches the port
// directly is now accounted for by its own address, whatever it claims.
//
// PRIVYCS_TRUSTED_PROXIES widens the set when another proxy or a container
// network sits in front. Getting that list wrong is the one way to hurt real
// users: an unlisted proxy makes every request look like it comes from that
// proxy, so all callers share one bucket and the endpoint locks itself.
func trustedClientIP(r *http.Request) string {
	peer := peerIP(r)
	if !isTrustedProxy(peer) {
		return peer
	}
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
		// First hop is the originating client; the rest is proxy chain.
		if first := strings.TrimSpace(strings.Split(fwd, ",")[0]); first != "" {
			return first
		}
	}
	if real := strings.TrimSpace(r.Header.Get("X-Real-IP")); real != "" {
		return real
	}
	return peer
}
