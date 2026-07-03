package main

import (
	"context"
	"os/exec"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// Helpers (prefixed AG1ShieMetrColl to avoid collisions with other
// *_agcov_test.go files in package main).
// ---------------------------------------------------------------------------

// ag1ShieMetrCollCmdOut returns a *exec.Cmd that prints s verbatim (exit 0).
func ag1ShieMetrCollCmdOut(s string) *exec.Cmd { return exec.Command("printf", "%s", s) }

// ag1ShieMetrCollCmdFail returns a *exec.Cmd guaranteed to fail (nonexistent
// binary), exercising error branches.
func ag1ShieMetrCollCmdFail() *exec.Cmd { return exec.Command("/nonexistent/ag1shield/binary") }

// ag1ShieMetrCollSwapCtxExec swaps execCommandContext to always return the
// given cmd and restores it on cleanup. Process-global swap => caller must
// NOT run in parallel.
func ag1ShieMetrCollSwapCtxExec(t *testing.T, factory func() *exec.Cmd) {
	t.Helper()
	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })
	execCommandContext = func(_ context.Context, _ string, _ ...string) *exec.Cmd {
		return factory()
	}
}

func ag1ShieMetrCollNewCollector() *ShieldMetricsCollector {
	return NewShieldMetricsCollector("ag1-agent", &WebSocketAgent{})
}

// ---------------------------------------------------------------------------
// SendShieldMetrics
// ---------------------------------------------------------------------------

func TestAG1ShieMetrCollSendShieldMetrics(t *testing.T) {
	c := ag1ShieMetrCollNewCollector()

	// Force getOverlayClientInterfaces to fail on both wg and awg -> empty
	// metrics, nil error from CollectShieldMetrics. SendShieldMetrics then
	// attempts to send via a not-authenticated WebSocketAgent{}, which must
	// surface as an error (not panic).
	ag1ShieMetrCollSwapCtxExec(t, ag1ShieMetrCollCmdFail)

	err := c.SendShieldMetrics(context.Background())
	if err == nil {
		t.Fatal("expected error from SendShieldMetrics with a not-authenticated wsAgent, got nil")
	}
	if !strings.Contains(err.Error(), "failed to send shield metrics") {
		t.Errorf("unexpected error: %v", err)
	}
}

// ---------------------------------------------------------------------------
// getExitPointInfo
// ---------------------------------------------------------------------------

func TestAG1ShieMetrCollGetExitPointInfoNoMatchingPeer(t *testing.T) {
	c := ag1ShieMetrCollNewCollector()

	// wg show <iface> dump output with a peer whose key does NOT match the
	// key we search for.
	dump := "iface-header-line\n" +
		"differentkey1234567890ABCDEF= (none) 10.20.30.40:51820 10.20.30.99/32 0 100 200 25\n"
	ag1ShieMetrCollSwapCtxExec(t, func() *exec.Cmd { return ag1ShieMetrCollCmdOut(dump) })

	_, err := c.getExitPointInfo(context.Background(), "abcdefghijklmnop1234567890ABCDEFtest=", "wg0")
	if err == nil {
		t.Fatal("expected error for non-matching peer, got nil")
	}
	if !strings.Contains(err.Error(), "no client IP found for peer") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestAG1ShieMetrCollGetExitPointInfoNoRoutingTable(t *testing.T) {
	c := ag1ShieMetrCollNewCollector()

	pubkey := "abcdefghijklmnop1234567890ABCDEFtest="
	// Matching peer key (first 16 chars must be contained in the dump entry).
	dump := "iface-header-line\n" +
		pubkey + " (none) 10.20.30.40:51820 10.20.30.99/32 0 100 200 25\n"
	ag1ShieMetrCollSwapCtxExec(t, func() *exec.Cmd { return ag1ShieMetrCollCmdOut(dump) })

	_, err := c.getExitPointInfo(context.Background(), pubkey, "wg0")
	if err == nil {
		t.Fatal("expected error: no routing table configured for the synthetic test IP")
	}
	if !strings.Contains(err.Error(), "no routing table for IP") {
		t.Errorf("unexpected error: %v", err)
	}
}

// ---------------------------------------------------------------------------
// getRoutingTableForIP -- raw exec.CommandContext("ip","rule","list"), not
// swappable via execCommandContext. Use a clientIP that is exceedingly
// unlikely to have a matching priority-1000 rule on any host.
// ---------------------------------------------------------------------------

func TestAG1ShieMetrCollGetRoutingTableForIP(t *testing.T) {
	c := ag1ShieMetrCollNewCollector()

	_, err := c.getRoutingTableForIP(context.Background(), "203.0.113.254")
	if err == nil {
		t.Skip("host unexpectedly has a matching priority-1000 ip-rule for the TEST-NET-3 address; nothing to assert")
	}
	if !strings.Contains(err.Error(), "no routing table found") {
		t.Errorf("unexpected error: %v", err)
	}
}

// ---------------------------------------------------------------------------
// getExitNamespaceFromTable -- raw exec.CommandContext("ip","route","show",
// "table", ...), not swappable. Use a table ID unlikely to exist.
// ---------------------------------------------------------------------------

func TestAG1ShieMetrCollGetExitNamespaceFromTable(t *testing.T) {
	c := ag1ShieMetrCollNewCollector()

	_, _, err := c.getExitNamespaceFromTable(context.Background(), "999999")
	if err == nil {
		t.Skip("host unexpectedly has a default route in table 999999; nothing to assert")
	}
}

// ---------------------------------------------------------------------------
// collectNamespaceLatency -- delegates to GetNSChecker().Check(), which in
// this hermetic test binary always fails fast (ns-checker subprocess stub +
// nonexistent namespace) and returns (false, 0).
// ---------------------------------------------------------------------------

func TestAG1ShieMetrCollCollectNamespaceLatency(t *testing.T) {
	c := ag1ShieMetrCollNewCollector()

	got := c.collectNamespaceLatency("ag1-nonexistent-namespace")
	if got != 0.0 {
		t.Errorf("collectNamespaceLatency for a nonexistent namespace = %v, want 0.0", got)
	}
}
