package main

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// ---------------------------------------------------------------------------
// Helpers (all prefixed Uc7ShieldMetrics to avoid clashing with other tests)
// ---------------------------------------------------------------------------

// uc7ShieldMetricsOutCmd returns an *exec.Cmd that prints output verbatim and exits 0.
func uc7ShieldMetricsOutCmd(output string) *exec.Cmd {
	return exec.Command("printf", "%s", output)
}

// uc7ShieldMetricsFailCmd returns an *exec.Cmd that exits non-zero.
func uc7ShieldMetricsFailCmd() *exec.Cmd {
	return exec.Command("false")
}

func uc7ShieldMetricsNewCollector() *ShieldMetricsCollector {
	return NewShieldMetricsCollector("agent-uc7", nil)
}

// ---------------------------------------------------------------------------
// Pure utility functions
// ---------------------------------------------------------------------------

func TestUc7ShieldMetricsParseEndpointIP(t *testing.T) {
	c := uc7ShieldMetricsNewCollector()
	cases := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"(none)", ""},
		{"192.168.1.1:51820", "192.168.1.1"},
		{"10.0.0.5:1", "10.0.0.5"},
		{"[2001:db8:abcd::1]:51418", "2001:db8:abcd::1"},
		{"[::1]:443", "::1"},
		{"nocolonhere", "nocolonhere"},
	}
	for _, tc := range cases {
		if got := c.parseEndpointIP(tc.in); got != tc.want {
			t.Errorf("parseEndpointIP(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestUc7ShieldMetricsDerivePeerName(t *testing.T) {
	c := uc7ShieldMetricsNewCollector()

	if got := c.derivePeerName("anykey", "10.100.113.3/32, fd00::1/128"); got != "client-10.100.113.3/32" {
		t.Errorf("derivePeerName with allowedIPs = %q", got)
	}
	// No allowed IPs, long public key -> peer-<first8>
	longKey := "abcdefghij0123456789ABCDEF=="
	if got := c.derivePeerName(longKey, ""); got != "peer-abcdefgh" {
		t.Errorf("derivePeerName long key = %q", got)
	}
	// No allowed IPs, short public key -> unknown-peer
	if got := c.derivePeerName("short", ""); got != "unknown-peer" {
		t.Errorf("derivePeerName short key = %q, want unknown-peer", got)
	}
}

func TestUc7ShieldMetricsMockGeoIPLookup(t *testing.T) {
	c := uc7ShieldMetricsNewCollector()
	g := c.mockGeoIPLookup("8.8.8.8")
	if g == nil || g.CountryCode != "XX" || g.Country != "Unknown" {
		t.Fatalf("mockGeoIPLookup = %+v", g)
	}
}

func TestUc7ShieldMetricsMockExitGeoLocation(t *testing.T) {
	c := uc7ShieldMetricsNewCollector()

	us := c.mockExitGeoLocation("us-east-1")
	if us.CountryCode != "US" || us.City != "New York" || us.Latitude == 0 {
		t.Errorf("mockExitGeoLocation us-east = %+v", us)
	}
	unknown := c.mockExitGeoLocation("AT-PR-104")
	if unknown.CountryCode != "XX" || unknown.Country != "Unknown" {
		t.Errorf("mockExitGeoLocation unknown = %+v", unknown)
	}
}

// ---------------------------------------------------------------------------
// determineConnectionStatus
// ---------------------------------------------------------------------------

func TestUc7ShieldMetricsDetermineConnectionStatus(t *testing.T) {
	c := uc7ShieldMetricsNewCollector()

	// Zero handshake -> disconnected.
	if got := c.determineConnectionStatus("wgShieldTest", ShieldPeerData{}); got != "disconnected" {
		t.Errorf("zero handshake status = %q, want disconnected", got)
	}

	// Recent handshake with traffic -> active (fresh tracker key).
	active := ShieldPeerData{
		PublicKey:       "uc7ShieldActiveKey",
		LatestHandshake: time.Now(),
		TransferRX:      4096,
	}
	if got := c.determineConnectionStatus("wgShieldTest", active); got != "active" && got != "degraded" {
		t.Errorf("recent handshake status = %q, want active/degraded", got)
	}
}

// ---------------------------------------------------------------------------
// Interval / lifecycle (no goroutine started)
// ---------------------------------------------------------------------------

func TestUc7ShieldMetricsIntervalAndStop(t *testing.T) {
	c := uc7ShieldMetricsNewCollector()

	if c.getInterval() != 30*time.Second {
		t.Fatalf("default interval = %v", c.getInterval())
	}

	// Same interval: no restart signal expected.
	c.UpdateInterval(30 * time.Second)
	select {
	case <-c.restartCh:
		t.Fatal("restart signalled for unchanged interval")
	default:
	}

	// Changed interval: restart signal enqueued (buffered chan).
	c.UpdateInterval(10 * time.Second)
	if c.getInterval() != 10*time.Second {
		t.Fatalf("interval not updated: %v", c.getInterval())
	}
	select {
	case <-c.restartCh:
	default:
		t.Fatal("expected restart signal after interval change")
	}

	// Stop is idempotent and must not panic.
	c.Stop()
	c.Stop()
	if !c.stopped {
		t.Fatal("collector not marked stopped")
	}
}

// ---------------------------------------------------------------------------
// getNamespaceLatency cache-hit path (avoids spawning ns-checker)
// ---------------------------------------------------------------------------

func TestUc7ShieldMetricsGetNamespaceLatencyCacheHit(t *testing.T) {
	c := uc7ShieldMetricsNewCollector()
	c.namespaceLatencyCache["ns-cached"] = 12.5

	if got := c.getNamespaceLatency(context.Background(), "ns-cached"); got != 12.5 {
		t.Fatalf("cache-hit latency = %v, want 12.5", got)
	}
}

// ---------------------------------------------------------------------------
// getActivePeers via execCommandContext swap
// ---------------------------------------------------------------------------

func TestUc7ShieldMetricsGetActivePeersParse(t *testing.T) {
	c := uc7ShieldMetricsNewCollector()

	// wg dump: first line = interface, remaining = peers.
	dump := strings.Join([]string{
		"privkey\tpubkey\t51820\toff",
		"PEERKEY1\tPSK\t203.0.113.9:51820\t10.100.113.3/32\t1700000000\t1024\t2048\t25",
		"PEERKEY2\tPSK\t(none)\t10.100.113.4/32\t0\t0\t0\t0",
		"",
	}, "\n")

	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })
	execCommandContext = func(_ context.Context, name string, _ ...string) *exec.Cmd {
		if name == "wg" {
			return uc7ShieldMetricsOutCmd(dump)
		}
		return uc7ShieldMetricsFailCmd()
	}

	peers, err := c.getActivePeers(context.Background(), "wg0")
	if err != nil {
		t.Fatalf("getActivePeers err = %v", err)
	}
	if len(peers) != 2 {
		t.Fatalf("peer count = %d, want 2", len(peers))
	}
	p0 := peers[0]
	if p0.PublicKey != "PEERKEY1" || p0.Endpoint != "203.0.113.9:51820" || p0.AllowedIPs != "10.100.113.3/32" {
		t.Errorf("peer0 parse wrong: %+v", p0)
	}
	if p0.TransferRX != 1024 || p0.TransferTX != 2048 || p0.PersistentKeepalive != 25 {
		t.Errorf("peer0 stats wrong: %+v", p0)
	}
	if p0.LatestHandshake.IsZero() {
		t.Error("peer0 handshake should be set")
	}
	if !peers[1].LatestHandshake.IsZero() {
		t.Error("peer1 handshake should be zero (unix 0)")
	}
}

func TestUc7ShieldMetricsGetActivePeersAwgFallback(t *testing.T) {
	c := uc7ShieldMetricsNewCollector()

	dump := "priv\tpub\t51820\toff\nAWGKEY\tPSK\t198.51.100.7:443\t10.9.0.2/32\t1700000000\t10\t20\t0\n"

	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })
	execCommandContext = func(_ context.Context, name string, _ ...string) *exec.Cmd {
		if name == "awg" {
			return uc7ShieldMetricsOutCmd(dump)
		}
		return uc7ShieldMetricsFailCmd() // wg fails -> awg fallback
	}

	peers, err := c.getActivePeers(context.Background(), "awg0")
	if err != nil {
		t.Fatalf("getActivePeers awg fallback err = %v", err)
	}
	if len(peers) != 1 || peers[0].PublicKey != "AWGKEY" {
		t.Fatalf("awg peers = %+v", peers)
	}
}

func TestUc7ShieldMetricsGetActivePeersBothFail(t *testing.T) {
	c := uc7ShieldMetricsNewCollector()

	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })
	execCommandContext = func(_ context.Context, _ string, _ ...string) *exec.Cmd {
		return uc7ShieldMetricsFailCmd()
	}

	if _, err := c.getActivePeers(context.Background(), "wg0"); err == nil {
		t.Fatal("expected error when both wg and awg fail")
	}
}

// ---------------------------------------------------------------------------
// getOverlayClientInterfaces via execCommandContext swap
// ---------------------------------------------------------------------------

func TestUc7ShieldMetricsGetOverlayClientInterfaces(t *testing.T) {
	c := uc7ShieldMetricsNewCollector()

	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })
	execCommandContext = func(_ context.Context, name string, _ ...string) *exec.Cmd {
		if name == "wg" {
			return uc7ShieldMetricsOutCmd("wg0 wg1\n")
		}
		return uc7ShieldMetricsOutCmd("") // awg: no interfaces
	}

	ifaces, err := c.getOverlayClientInterfaces(context.Background())
	if err != nil {
		t.Fatalf("getOverlayClientInterfaces err = %v", err)
	}
	// Missing config files -> defaults to include all WG interfaces.
	if len(ifaces) != 2 {
		t.Fatalf("interface count = %d, want 2 (%+v)", len(ifaces), ifaces)
	}
	for _, i := range ifaces {
		if i.InterfaceRole != "overlay_clients" {
			t.Errorf("interface role = %q, want overlay_clients", i.InterfaceRole)
		}
	}
}

func TestUc7ShieldMetricsGetOverlayClientInterfacesEmpty(t *testing.T) {
	c := uc7ShieldMetricsNewCollector()

	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })
	execCommandContext = func(_ context.Context, _ string, _ ...string) *exec.Cmd {
		// wg fails and awg produces no output -> early empty return.
		return uc7ShieldMetricsFailCmd()
	}

	ifaces, err := c.getOverlayClientInterfaces(context.Background())
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(ifaces) != 0 {
		t.Fatalf("expected 0 interfaces, got %d", len(ifaces))
	}
}

// ---------------------------------------------------------------------------
// CollectShieldMetrics: interface loop with no active peers (no raw-exec paths)
// ---------------------------------------------------------------------------

func TestUc7ShieldMetricsCollectNoPeers(t *testing.T) {
	c := uc7ShieldMetricsNewCollector()

	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })
	execCommandContext = func(_ context.Context, name string, args ...string) *exec.Cmd {
		joined := strings.Join(args, " ")
		if name == "wg" && strings.Contains(joined, "interfaces") {
			return uc7ShieldMetricsOutCmd("wg0\n")
		}
		if name == "wg" && strings.Contains(joined, "dump") {
			// header-only dump -> zero peers -> interface skipped
			return uc7ShieldMetricsOutCmd("priv\tpub\t51820\toff\n")
		}
		return uc7ShieldMetricsFailCmd()
	}

	metrics, err := c.CollectShieldMetrics(context.Background())
	if err != nil {
		t.Fatalf("CollectShieldMetrics err = %v", err)
	}
	if len(metrics) != 0 {
		t.Fatalf("expected 0 metrics (no active peers), got %d", len(metrics))
	}
}

func TestUc7ShieldMetricsCollectNoInterfaces(t *testing.T) {
	c := uc7ShieldMetricsNewCollector()

	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })
	execCommandContext = func(_ context.Context, _ string, _ ...string) *exec.Cmd {
		return uc7ShieldMetricsFailCmd()
	}

	metrics, err := c.CollectShieldMetrics(context.Background())
	if err != nil {
		t.Fatalf("CollectShieldMetrics err = %v", err)
	}
	if len(metrics) != 0 {
		t.Fatalf("expected 0 metrics, got %d", len(metrics))
	}
}
