package main

import "testing"

// Uc10LatencyNewCollector returns a bare collector; the pure/no-ping code paths
// under test do not touch any struct fields.
func uc10LatencyNewCollector() *WSMetricsCollector {
	return &WSMetricsCollector{}
}

func TestUc10LatencyParseLatencyFromOutput(t *testing.T) {
	c := uc10LatencyNewCollector()

	cases := []struct {
		name   string
		output string
		want   float64
	}{
		{"empty", "", 0},
		{"no time token", "PING 1.1.1.1 56 bytes\nrtt min avg max", 0},
		{"valid ms suffix stripped by space", "64 bytes from 1.1.1.1: icmp_seq=1 ttl=57 time=12.3 ms", 12.3},
		{"valid integer", "time=42 ms", 42},
		{"unparseable time value", "time=abc ms", 0},
		{"first matching line wins", "time=5.5 ms\ntime=9.9 ms", 5.5},
		{"time token without value part", "time=", 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := c.parseLatencyFromOutput(tc.output); got != tc.want {
				t.Fatalf("parseLatencyFromOutput(%q) = %v, want %v", tc.output, got, tc.want)
			}
		})
	}
}

func TestUc10LatencyCollectPeerLatencyWithEndpointEmpty(t *testing.T) {
	c := uc10LatencyNewCollector()

	if got := c.collectPeerLatencyWithEndpoint("", "endpoint:51820"); got != 0.0 {
		t.Fatalf("empty allowedIPs = %v, want 0", got)
	}
	if got := c.collectPeerLatencyWithEndpoint("(none)", "endpoint:51820"); got != 0.0 {
		t.Fatalf("(none) allowedIPs = %v, want 0", got)
	}
}

func TestUc10LatencyCollectPeerLatencyWithEndpointNoPingPaths(t *testing.T) {
	c := uc10LatencyNewCollector()

	// Each allowed IP resolves through pingAllowedIP to a branch that returns 0
	// WITHOUT issuing a real ping:
	//   - "10.0.0.0/8"   -> no matching CIDR suffix -> 0
	//   - "10.0.0.5/24"  -> pingRouterGateway, networkIP not ".0" -> 0
	got := c.collectPeerLatencyWithEndpoint(" 10.0.0.0/8 , 10.0.0.5/24 ", "endpoint:51820")
	if got != 0.0 {
		t.Fatalf("non-pingable allowedIPs = %v, want 0", got)
	}
}

func TestUc10LatencyPingAllowedIPNoMatch(t *testing.T) {
	c := uc10LatencyNewCollector()

	// A CIDR that matches none of the recognized suffixes returns 0 without pinging.
	if got := c.pingAllowedIP("10.0.0.0/8"); got != 0.0 {
		t.Fatalf("pingAllowedIP(/8) = %v, want 0", got)
	}
	if got := c.pingAllowedIP("bare-host"); got != 0.0 {
		t.Fatalf("pingAllowedIP(bare) = %v, want 0", got)
	}
}

func TestUc10LatencyPingRouterGatewayNonNetworkAddress(t *testing.T) {
	c := uc10LatencyNewCollector()

	// networkIP does not end in ".0" -> returns 0 before any ping.
	if got := c.pingRouterGateway("10.0.0.5/24"); got != 0.0 {
		t.Fatalf("pingRouterGateway(non-.0) = %v, want 0", got)
	}
	if got := c.pingRouterGateway("192.168.1.42/16"); got != 0.0 {
		t.Fatalf("pingRouterGateway(non-.0 /16) = %v, want 0", got)
	}
}
