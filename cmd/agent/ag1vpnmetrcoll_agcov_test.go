package main

import (
	"context"
	"os/exec"
	"testing"
	"time"
)

func AG1VpnMetrCollFakeRunCtxSuccess(ctx context.Context, name string, args ...string) *exec.Cmd {
	return exec.Command("printf", "%s", "64 bytes from x: icmp_seq=1 ttl=64 time=1.23 ms\n")
}

func AG1VpnMetrCollFakeRunCtxFail(ctx context.Context, name string, args ...string) *exec.Cmd {
	return exec.Command("false")
}

// ============================================================================
// discoverSubnetGateway
// ============================================================================

func TestAG1VpnMetrCollDiscoverSubnetGatewayAllCandidatesFail(t *testing.T) {
	orig := runCommandContext
	t.Cleanup(func() { runCommandContext = orig })
	runCommandContext = AG1VpnMetrCollFakeRunCtxFail

	v := NewVPNMetricsCollector()
	gw := v.discoverSubnetGateway("10.99.99")
	if gw != "" {
		t.Errorf("expected empty gateway when all candidates fail, got %q", gw)
	}
}

func TestAG1VpnMetrCollDiscoverSubnetGatewayCachedHit(t *testing.T) {
	orig := runCommandContext
	t.Cleanup(func() { runCommandContext = orig })
	runCommandContext = AG1VpnMetrCollFakeRunCtxSuccess

	v := NewVPNMetricsCollector()
	v.cachedSubnetGWs["10.99.99"] = "10.99.99.1"

	gw := v.discoverSubnetGateway("10.99.99")
	if gw != "10.99.99.1" {
		t.Errorf("expected cached gateway to be returned, got %q", gw)
	}
}

func TestAG1VpnMetrCollDiscoverSubnetGatewayStaleCacheRemoved(t *testing.T) {
	orig := runCommandContext
	t.Cleanup(func() { runCommandContext = orig })
	runCommandContext = AG1VpnMetrCollFakeRunCtxFail

	v := NewVPNMetricsCollector()
	v.cachedSubnetGWs["10.99.99"] = "10.99.99.1"

	gw := v.discoverSubnetGateway("10.99.99")
	if gw != "" {
		t.Errorf("expected empty gateway after stale cache removal, got %q", gw)
	}
	if _, exists := v.cachedSubnetGWs["10.99.99"]; exists {
		t.Error("expected stale cache entry to be removed")
	}
}

func TestAG1VpnMetrCollDiscoverSubnetGatewayCandidateSucceeds(t *testing.T) {
	orig := runCommandContext
	t.Cleanup(func() { runCommandContext = orig })
	runCommandContext = AG1VpnMetrCollFakeRunCtxSuccess

	v := NewVPNMetricsCollector()
	gw := v.discoverSubnetGateway("10.55.55")
	if gw == "" {
		t.Error("expected a candidate gateway to be discovered")
	}
	if cached, ok := v.cachedSubnetGWs["10.55.55"]; !ok || cached != gw {
		t.Error("expected discovered gateway to be cached")
	}
}

// ============================================================================
// pingNamespaceWithContext
// ============================================================================

func TestAG1VpnMetrCollPingNamespaceWithContextExpiredDeadline(t *testing.T) {
	v := NewVPNMetricsCollector()
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()

	latency := v.pingNamespaceWithContext(ctx, "ns-does-not-exist")
	if latency != -1 {
		t.Errorf("expected -1 for an already-expired deadline, got %v", latency)
	}
}

func TestAG1VpnMetrCollPingNamespaceWithContextUnreachableNamespace(t *testing.T) {
	v := NewVPNMetricsCollector()
	ctx := context.Background()

	latency := v.pingNamespaceWithContext(ctx, "ns-does-not-exist-12345")
	if latency != 0 {
		t.Errorf("expected 0 for an unreachable namespace with a non-cancelled context, got %v", latency)
	}
}

// ============================================================================
// batchPingNamespaces
// ============================================================================

func TestAG1VpnMetrCollBatchPingNamespacesEmpty(t *testing.T) {
	v := NewVPNMetricsCollector()
	result := v.batchPingNamespaces([]string{})
	if result != nil {
		t.Errorf("expected nil result for empty namespace list, got %v", result)
	}
}

func TestAG1VpnMetrCollBatchPingNamespacesUnreachable(t *testing.T) {
	v := NewVPNMetricsCollector()
	result := v.batchPingNamespaces([]string{"ns-does-not-exist-12345"})
	// Result map may be nil or contain a zero/negative value for the
	// unreachable namespace - just verify it does not panic and, if
	// present, is non-positive (unreachable).
	if lat, ok := result["ns-does-not-exist-12345"]; ok && lat > 0 {
		t.Errorf("expected non-positive latency for unreachable namespace, got %v", lat)
	}
}
