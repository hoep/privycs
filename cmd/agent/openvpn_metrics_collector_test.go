package main

import "testing"

// TestExtractIPFromRealAddress covers the pure parser that strips an
// OpenVPN management-interface RealAddress (host:port, possibly with a
// protocol prefix and/or bracketed IPv6) down to the bare IP. This is the
// only I/O-free function in openvpn_metrics_collector.go; everything else
// touches the management socket, exec, file glob, or the WebSocket sender.
func TestExtractIPFromRealAddress(t *testing.T) {
	tests := []struct {
		name string
		addr string
		want string
	}{
		// --- representative, well-formed inputs ---
		{"ipv4 host:port", "1.2.3.4:1194", "1.2.3.4"},
		{"ipv4 udp prefix", "udp:1.2.3.4:1194", "1.2.3.4"},
		{"ipv4 tcp prefix", "tcp:203.0.113.7:443", "203.0.113.7"},
		{"ipv6 bracket no prefix", "[2001:db8::1]:1194", "2001:db8::1"},
		{"ipv6 bracket udp6 prefix", "udp6:[::1]:1194", "::1"},
		{"ipv6 bracket tcp6 prefix", "tcp6:[2001:db8:abcd::42]:5555", "2001:db8:abcd::42"},
		{"ipv4 mapped bracket", "[::ffff:192.0.2.10]:9000", "::ffff:192.0.2.10"},

		// --- edge cases ---
		{"empty", "", ""},
		{"ipv4 no port", "1.2.3.4", "1.2.3.4"},
		{"hostname no port", "vpn.example.com", "vpn.example.com"},
		{"hostname with port", "vpn.example.com:1194", "vpn.example.com"},
		{"high port number", "198.51.100.200:65535", "198.51.100.200"},
		// prefix-looking token that is NOT a known protocol is left intact,
		// then trimmed at the last colon as a host:port.
		{"unknown prefix kept", "sctp:1.2.3.4:1194", "sctp:1.2.3.4"},
		// bracket present but unterminated -> bracket branch is skipped,
		// falls through to last-colon trimming.
		{"unterminated bracket", "[2001:db8::1:1194", "[2001:db8::1"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := extractIPFromRealAddress(tc.addr); got != tc.want {
				t.Fatalf("extractIPFromRealAddress(%q) = %q, want %q", tc.addr, got, tc.want)
			}
		})
	}
}

// TestExtractIPFromRealAddress_BareIPv6Limitation documents a known
// limitation rather than asserting the (technically incorrect) output as if
// it were desired behavior. A bare IPv6 literal with NO surrounding brackets
// (e.g. "::1" or "2001:db8::1") is not a shape OpenVPN emits for a
// RealAddress (it always carries host:port, with IPv6 bracketed), so this
// path is effectively dead for real input. The parser, having no port to
// strip, treats the final colon-group as a "port" and returns a truncated
// address. We pin the CURRENT behavior so a future correctness fix is a
// visible, intentional change.
func TestExtractIPFromRealAddress_BareIPv6Limitation(t *testing.T) {
	// "::1" -> LastIndex(":") points at the second colon (index 1) -> "::1"[:1] = ":".
	if got := extractIPFromRealAddress("::1"); got != ":" {
		t.Fatalf("documented-limitation changed: extractIPFromRealAddress(%q) = %q, want %q", "::1", got, ":")
	}
	// "2001:db8::1" -> truncated at the last colon -> "2001:db8:".
	if got := extractIPFromRealAddress("2001:db8::1"); got != "2001:db8:" {
		t.Fatalf("documented-limitation changed: extractIPFromRealAddress(%q) = %q, want %q", "2001:db8::1", got, "2001:db8:")
	}
}
