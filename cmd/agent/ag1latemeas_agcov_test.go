package main

import (
	"testing"
)

// Note: pingIP (and the candidate-ping loop inside pingRouterGateway) shells
// out via a hardcoded exec.CommandContext - there is no package-level var to
// swap here. The tests below target documentation/reserved addresses
// (RFC 5737 TEST-NET-2, 198.51.100.0/24) that are guaranteed unreachable, so
// the single bounded (500ms context timeout) ICMP probe fails fast and
// deterministically without touching any real host.

func AG1LateMeasNewCollector() *WSMetricsCollector {
	return &WSMetricsCollector{}
}

// ============================================================================
// pingRouterGateway
// ============================================================================

func TestAG1LateMeasPingRouterGatewayNonNetworkAddress(t *testing.T) {
	c := AG1LateMeasNewCollector()
	// networkIP does not end in ".0" -> returns 0 before issuing any ping.
	if got := c.pingRouterGateway("10.20.30.5/24"); got != 0.0 {
		t.Fatalf("pingRouterGateway(non-.0) = %v, want 0", got)
	}
}

func TestAG1LateMeasPingRouterGatewayUnreachableCandidates(t *testing.T) {
	c := AG1LateMeasNewCollector()
	// 198.51.100.0/24 is RFC 5737 TEST-NET-2 (documentation range) -
	// guaranteed unreachable, so both candidates (198.51.100.254 / .1) time
	// out via the 500ms context deadline in pingIP.
	got := c.pingRouterGateway("198.51.100.0/24")
	if got != 0.0 {
		t.Fatalf("pingRouterGateway(unreachable) = %v, want 0", got)
	}
}

// ============================================================================
// pingIP
// ============================================================================

func TestAG1LateMeasPingIPUnreachable(t *testing.T) {
	c := AG1LateMeasNewCollector()
	got := c.pingIP("198.51.100.77") // TEST-NET-2, guaranteed unreachable
	if got != 0.0 {
		t.Fatalf("pingIP(unreachable) = %v, want 0", got)
	}
}

// ============================================================================
// collectNamespaceLatency
// ============================================================================

func TestAG1LateMeasCollectNamespaceLatencyUnreachable(t *testing.T) {
	c := AG1LateMeasNewCollector()
	got := c.collectNamespaceLatency("ag1-latemeas-nonexistent-namespace")
	if got != 0.0 {
		t.Fatalf("collectNamespaceLatency(nonexistent) = %v, want 0.0", got)
	}
}
