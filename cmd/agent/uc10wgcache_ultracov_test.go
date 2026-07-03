package main

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// Uc10WgCacheNewCollector builds a bare collector suitable for exercising the
// pure / cache methods without starting any ticker goroutines.
func Uc10WgCacheNewCollector() *WSMetricsCollector {
	return &WSMetricsCollector{agentID: "uc10-agent", location: "uc10-loc"}
}

// Uc10WgCacheSwapExec swaps the process-global execCommand var and restores it.
func Uc10WgCacheSwapExec(t *testing.T, fn func(name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// ---------------------------------------------------------------------------
// formatHandshakeAgo (pure)
// ---------------------------------------------------------------------------

func TestUc10WgCacheFormatHandshakeAgo(t *testing.T) {
	c := Uc10WgCacheNewCollector()

	if got := c.formatHandshakeAgo(time.Time{}); got != "never" {
		t.Fatalf("zero time: want never, got %q", got)
	}

	now := time.Now()
	cases := []struct {
		name string
		when time.Time
		want string
	}{
		{"seconds", now.Add(-5 * time.Second), "seconds ago"},
		{"minutes", now.Add(-5 * time.Minute), "minutes ago"},
		{"hours", now.Add(-3 * time.Hour), "hours ago"},
		{"days", now.Add(-50 * time.Hour), "days ago"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := c.formatHandshakeAgo(tc.when)
			if !strings.HasSuffix(got, tc.want) {
				t.Fatalf("%s: want suffix %q, got %q", tc.name, tc.want, got)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// parseWireGuardDump (pure aside from stateful tracker)
// ---------------------------------------------------------------------------

func Uc10WgCacheIfaceMap(data *WireGuardData) map[string]WireGuardInterfaceData {
	m := make(map[string]WireGuardInterfaceData)
	for _, iface := range data.Interfaces {
		m[iface.Name] = iface
	}
	return m
}

func TestUc10WgCacheParseWireGuardDump(t *testing.T) {
	c := Uc10WgCacheNewCollector()

	// Build a dump exercising every branch of the parser.
	lines := []string{
		// peer line for wg0 (9 fields)
		strings.Join([]string{"wg0", "PUBKEYAAA", "PSK", "1.2.3.4:51820", "10.0.0.2/32", "1700000000", "1024", "2048", "25"}, "\t"),
		// interface header for wg1 (5 fields) -> registered, no peers
		strings.Join([]string{"wg1", "PRIV", "PUB", "51821", "off"}, "\t"),
		// AWG interface header (22 fields) -> registered, no peers
		strings.Join([]string{"awg0", "PRIV", "PUB", "51900", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15", "16", "17", "off"}, "\t"),
		// too-few-fields line -> skipped
		"singleton",
		// identical first-two-fields peer line (9 fields) -> skipped before register
		strings.Join([]string{"wg2", "wg2", "PSK", "e", "a", "0", "0", "0", "0"}, "\t"),
		// peer with handshake=0 (9 fields) on wg3
		strings.Join([]string{"wg3", "PUBKEYB", "PSK", "5.6.7.8:1", "10.0.0.3/32", "0", "100", "200", "0"}, "\t"),
	}
	data := c.parseWireGuardDump(strings.Join(lines, "\n"))
	if data == nil {
		t.Fatal("nil data")
	}
	m := Uc10WgCacheIfaceMap(data)

	wg0, ok := m["wg0"]
	if !ok || len(wg0.Peers) != 1 {
		t.Fatalf("wg0 missing or wrong peer count: %+v", wg0)
	}
	p := wg0.Peers[0]
	if p.PublicKey != "PUBKEYAAA" || p.Endpoint != "1.2.3.4:51820" || p.AllowedIPs != "10.0.0.2/32" {
		t.Fatalf("wg0 peer fields wrong: %+v", p)
	}
	if p.RxBytes != 1024 || p.TxBytes != 2048 || p.HandshakeTime != 1700000000 {
		t.Fatalf("wg0 peer counters wrong: %+v", p)
	}

	if wg1, ok := m["wg1"]; !ok || len(wg1.Peers) != 0 {
		t.Fatalf("wg1 header should register with zero peers: %+v", wg1)
	}
	if awg, ok := m["awg0"]; !ok || len(awg.Peers) != 0 {
		t.Fatalf("awg0 header should register with zero peers: %+v", awg)
	}
	if _, ok := m["wg2"]; ok {
		t.Fatal("wg2 identical-first-two peer must NOT register interface")
	}
	wg3, ok := m["wg3"]
	if !ok || len(wg3.Peers) != 1 {
		t.Fatalf("wg3 missing: %+v", wg3)
	}
	if wg3.Peers[0].HandshakeTime != 0 {
		t.Fatalf("wg3 handshake should be 0, got %d", wg3.Peers[0].HandshakeTime)
	}
}

func TestUc10WgCacheParseWireGuardDumpEmpty(t *testing.T) {
	c := Uc10WgCacheNewCollector()
	data := c.parseWireGuardDump("")
	if data == nil || len(data.Interfaces) != 0 {
		t.Fatalf("empty dump should yield zero interfaces, got %+v", data)
	}
}

// ---------------------------------------------------------------------------
// updateWireGuardCache (execCommand-backed)
// ---------------------------------------------------------------------------

func TestUc10WgCacheUpdateCacheHit(t *testing.T) {
	c := Uc10WgCacheNewCollector()
	existing := &WireGuardData{Interfaces: []WireGuardInterfaceData{{Name: "wgX"}}, Timestamp: time.Now()}
	c.cachedWgData = existing
	c.lastWgUpdate = time.Now()

	called := false
	Uc10WgCacheSwapExec(t, func(name string, args ...string) *exec.Cmd {
		called = true
		return exec.Command("true")
	})

	c.updateWireGuardCache()
	if called {
		t.Fatal("fresh cache must short-circuit without calling execCommand")
	}
	if c.cachedWgData != existing {
		t.Fatal("cached data pointer must be unchanged on cache hit")
	}
}

func TestUc10WgCacheUpdateEmptyOutput(t *testing.T) {
	c := Uc10WgCacheNewCollector()
	Uc10WgCacheSwapExec(t, func(name string, args ...string) *exec.Cmd {
		// Everything empty: wg/awg dumps empty, `ip netns list` empty.
		return exec.Command("true")
	})

	c.updateWireGuardCache()
	if c.cachedWgData == nil {
		t.Fatal("empty output with nil cache must seed an empty WireGuardData")
	}
	if len(c.cachedWgData.Interfaces) != 0 {
		t.Fatalf("expected zero interfaces, got %d", len(c.cachedWgData.Interfaces))
	}
}

func TestUc10WgCacheUpdatePopulated(t *testing.T) {
	c := Uc10WgCacheNewCollector()
	dump := strings.Join([]string{"wg0", "PUBK", "PSK", "1.2.3.4:1", "10.0.0.9/32", "0", "0", "0", "0"}, "\t")
	Uc10WgCacheSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "wg" {
			return exec.Command("printf", "%s", dump)
		}
		// awg empty, `ip netns list` empty.
		return exec.Command("true")
	})

	c.updateWireGuardCache()
	if c.cachedWgData == nil {
		t.Fatal("cache not populated")
	}
	m := Uc10WgCacheIfaceMap(c.cachedWgData)
	if _, ok := m["wg0"]; !ok {
		t.Fatalf("wg0 not parsed into cache: %+v", c.cachedWgData.Interfaces)
	}
}

// ---------------------------------------------------------------------------
// collectNamespaceWireGuardDump / fallback (execCommand-backed)
// ---------------------------------------------------------------------------

func TestUc10WgCacheCollectNamespaceDumpEmpty(t *testing.T) {
	c := Uc10WgCacheNewCollector()
	Uc10WgCacheSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("true") // empty netns list
	})
	if out := c.collectNamespaceWireGuardDump(); out != "" {
		t.Fatalf("empty netns list must yield empty string, got %q", out)
	}
}

func TestUc10WgCacheCollectNamespaceDumpBatch(t *testing.T) {
	c := Uc10WgCacheNewCollector()
	batchOut := "NS:ns-test1\n" + strings.Join([]string{"wg0", "PUBKEY"}, "\t") + "\n"
	Uc10WgCacheSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "ip" {
			// `ip netns list` output; the non-ns- line must be filtered out.
			return exec.Command("printf", "%s", "ns-test1 (id: 1)\nother-thing\n")
		}
		if name == "bash" {
			return exec.Command("printf", "%s", batchOut)
		}
		return exec.Command("true")
	})

	out := c.collectNamespaceWireGuardDump()
	if !strings.Contains(out, "wg0@ns-test1") {
		t.Fatalf("expected namespace-tagged interface, got %q", out)
	}
}

func TestUc10WgCacheCollectNamespaceDumpFallback(t *testing.T) {
	c := Uc10WgCacheNewCollector()
	line := strings.Join([]string{"wg0", "PUBKEY", "endpoint"}, "\t") + "\n"
	Uc10WgCacheSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", line)
	})

	out := c.collectNamespaceWireGuardDumpFallback([]string{"ns-x"})
	if !strings.Contains(out, "wg0@ns-x") {
		t.Fatalf("fallback expected namespace-tagged interface, got %q", out)
	}
}

// ---------------------------------------------------------------------------
// collectAllLatenciesBatch
// ---------------------------------------------------------------------------

func TestUc10WgCacheCollectAllLatenciesBatchEmpty(t *testing.T) {
	c := Uc10WgCacheNewCollector()
	if m := c.collectAllLatenciesBatch(nil); m == nil || len(m) != 0 {
		t.Fatalf("nil interfaces must yield empty map, got %+v", m)
	}
}

func TestUc10WgCacheCollectAllLatenciesBatchInactive(t *testing.T) {
	c := Uc10WgCacheNewCollector()
	ifaces := []WireGuardInterfaceData{
		{Name: "wg0", Peers: []WireGuardPeerData{
			{PublicKey: "A", AllowedIPs: "10.0.0.2/32", IsActive: false}, // inactive -> skipped
			{PublicKey: "B", AllowedIPs: "(none)", IsActive: true},       // (none) -> skipped
			{PublicKey: "C", AllowedIPs: "", IsActive: true},             // empty -> skipped
		}},
	}
	if m := c.collectAllLatenciesBatch(ifaces); m == nil || len(m) != 0 {
		t.Fatalf("no eligible peers must yield empty map, got %+v", m)
	}
}

func TestUc10WgCacheCollectAllLatenciesBatchActivePeer(t *testing.T) {
	// Exercises the goroutine / result-channel / join path. The active peer's
	// AllowedIP is unroutable so the (real, self-bounded) ping fails fast and the
	// map stays empty; the point is that the function spawns, joins, and returns
	// cleanly under -race. It joins all ping goroutines before returning.
	c := Uc10WgCacheNewCollector()
	ifaces := []WireGuardInterfaceData{
		{Name: "wg0", Peers: []WireGuardPeerData{
			{PublicKey: "A", Endpoint: "1.2.3.4:1", AllowedIPs: "10.255.255.255/32", IsActive: true},
		}},
	}
	m := c.collectAllLatenciesBatch(ifaces)
	if m == nil {
		t.Fatal("batch must return a non-nil map")
	}
}

// ---------------------------------------------------------------------------
// createInterfaceMetricFromCacheWithLatency
// ---------------------------------------------------------------------------

func TestUc10WgCacheCreateInterfaceMetric(t *testing.T) {
	c := Uc10WgCacheNewCollector()
	hs := time.Now().Add(-30 * time.Second).Unix()
	iface := WireGuardInterfaceData{
		Name: "uc10wg0", // fake name: /proc/net/dev lookup returns 0,0
		Peers: []WireGuardPeerData{
			{PublicKey: "ACT", Endpoint: "1.2.3.4:1", AllowedIPs: "10.0.0.2/32", RxBytes: 100, TxBytes: 200, HandshakeTime: hs, IsActive: true},
			{PublicKey: "INA", Endpoint: "5.6.7.8:1", AllowedIPs: "10.0.0.3/32", RxBytes: 10, TxBytes: 20, HandshakeTime: 0, IsActive: false},
		},
	}
	latencyMap := map[LatencyKey]float64{
		{InterfaceName: "uc10wg0", PeerIndex: 0}: 12.5,
	}

	m := c.createInterfaceMetricFromCacheWithLatency(iface, latencyMap)
	if m == nil {
		t.Fatal("nil metric")
	}
	if m.TotalPeers != 2 || m.ConnectedPeers != 1 {
		t.Fatalf("peer counts wrong: total=%d connected=%d", m.TotalPeers, m.ConnectedPeers)
	}
	if m.InterfaceType != "wireguard" || m.Status != "active" {
		t.Fatalf("interface meta wrong: %+v", m)
	}
	if m.LatencyMs != 12.5 {
		t.Fatalf("avg latency want 12.5, got %v", m.LatencyMs)
	}
	if len(m.Peers) != 2 {
		t.Fatalf("expected 2 peer metrics, got %d", len(m.Peers))
	}
	if m.Peers[0].Status != "active" || m.Peers[0].LatencyMs != 12.5 {
		t.Fatalf("active peer wrong: %+v", m.Peers[0])
	}
	if m.Peers[0].HandshakeAgo == "" {
		t.Fatal("active peer should have a handshake-ago string")
	}
	if m.Peers[1].Status != "inactive" {
		t.Fatalf("inactive peer wrong: %+v", m.Peers[1])
	}
	// Peer traffic dominates the (zero) /proc traffic for the fake interface.
	if m.BytesReceived != 110 || m.BytesSent != 220 {
		t.Fatalf("aggregate traffic wrong: rx=%d tx=%d", m.BytesReceived, m.BytesSent)
	}
}

// ---------------------------------------------------------------------------
// collectVPNInterfaceMetricsFromCache
// ---------------------------------------------------------------------------

func TestUc10WgCacheCollectVPNInterfaceMetricsNil(t *testing.T) {
	c := Uc10WgCacheNewCollector()
	if got := c.collectVPNInterfaceMetricsFromCache(context.Background()); got != nil {
		t.Fatalf("nil cache must yield nil metrics, got %+v", got)
	}
}

func TestUc10WgCacheCollectVPNInterfaceMetricsFromCache(t *testing.T) {
	c := Uc10WgCacheNewCollector()
	c.cachedWgData = &WireGuardData{
		Interfaces: []WireGuardInterfaceData{
			{Name: "uc10wg1", Peers: []WireGuardPeerData{
				{PublicKey: "P1", AllowedIPs: "10.0.0.5/32", RxBytes: 5, TxBytes: 6, IsActive: false},
			}},
		},
		Timestamp: time.Now(),
	}

	metrics := c.collectVPNInterfaceMetricsFromCache(context.Background())
	if len(metrics) != 1 {
		t.Fatalf("expected 1 interface metric, got %d", len(metrics))
	}
	if metrics[0].InterfaceName != "uc10wg1" || metrics[0].TotalPeers != 1 {
		t.Fatalf("metric wrong: %+v", metrics[0])
	}
}
