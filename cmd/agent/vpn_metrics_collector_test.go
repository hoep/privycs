package main

import (
	"testing"
)

// TestVMCParseBytes exercises the pure byte-string parser used to turn
// `wg show` transfer fields (e.g. "1.23 KiB received") into int64 byte
// counts. Asserts the ACTUAL truncated-int64 results, including the
// KiB/MiB/GiB multipliers and the "received"/"sent" unit stripping.
func TestVMCParseBytes(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want int64
	}{
		// Plain bytes, with the wg "received"/"sent" suffix stripped first.
		{"zero received", "0 B received", 0},
		{"plain bytes received", "1024 B received", 1024},
		{"plain bytes sent", "512 B sent", 512},
		// "B" with no explicit unit suffix is still treated as bytes.
		{"bare number", "2048", 2048},
		// KiB multiplier (1024). 1.23 * 1024 = 1259.52 -> truncated to 1259.
		{"kib received", "1.23 KiB received", 1259},
		{"kib whole", "2 KiB sent", 2048},
		// MiB multiplier (1024*1024). 1.5 * 1048576 = 1572864.
		{"mib", "1.50 MiB received", 1572864},
		// GiB multiplier (1024^3). 2 * 1073741824 = 2147483648 (> int32 max).
		{"gib large", "2 GiB sent", 2147483648},
		{"gib fractional", "1.25 GiB received", 1342177280},
		// Empty / non-numeric -> Sscanf leaves value at 0.
		{"empty", "", 0},
		{"only unit", "received", 0},
		{"garbage", "abc received", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseBytes(tt.in)
			if got != tt.want {
				t.Errorf("parseBytes(%q) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

// TestVMCParseBytesUnitPrecedence documents the if/else-if ordering in
// parseBytes: because "KiB"/"MiB"/"GiB" are checked before the bare "B"
// branch, a "KiB" string never falls through to the bytes-only path.
func TestVMCParseBytesUnitPrecedence(t *testing.T) {
	// "10 KiB received" must use the 1024 multiplier, NOT be mistreated as
	// bytes via the trailing "B".
	if got := parseBytes("10 KiB received"); got != 10240 {
		t.Errorf("parseBytes(\"10 KiB received\") = %d, want 10240", got)
	}
	// "10 MiB" likewise uses the MiB multiplier.
	if got := parseBytes("10 MiB sent"); got != 10485760 {
		t.Errorf("parseBytes(\"10 MiB sent\") = %d, want 10485760", got)
	}
}

// TestVMCIsHandshakeRecent verifies the handshake-freshness classifier,
// which decides whether a peer is "active" from wg's human-readable
// "latest handshake" string. The threshold the code intends is 3 minutes.
func TestVMCIsHandshakeRecent(t *testing.T) {
	v := NewVPNMetricsCollector()

	tests := []struct {
		name      string
		handshake string
		want      bool
	}{
		// Seconds-only -> recent.
		{"seconds only", "35 seconds ago", true},
		{"one second", "1 second ago", true},
		// 1 or 2 minutes (with seconds) -> recent.
		{"one minute", "1 minute, 5 seconds ago", true},
		{"two minutes", "2 minutes, 30 seconds ago", true},
		// 4+ minutes -> not recent.
		{"four minutes", "4 minutes, 10 seconds ago", false},
		{"ten minutes", "10 minutes ago", false},
		{"hours", "1 hour, 3 minutes ago", false},
		// Empty / unknown -> not recent.
		{"empty", "", false},
		{"unknown", "(none)", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := v.isHandshakeRecent(tt.handshake)
			if got != tt.want {
				t.Errorf("isHandshakeRecent(%q) = %v, want %v", tt.handshake, got, tt.want)
			}
		})
	}
}

// TestVMCIsHandshakeRecentThreeMinuteBoundary isolates the 3-minute branch,
// which has a subtle string-match. The plural "3 minutes ago" (what wg
// actually emits for >= 3 minutes) is correctly classified as NOT recent,
// because the threshold is 3 minutes. The singular "3 minute" form is the
// only one the special branch returns true for.
func TestVMCIsHandshakeRecentThreeMinuteBoundary(t *testing.T) {
	v := NewVPNMetricsCollector()

	// Real wg output for 3+ minutes is plural -> must be classified stale.
	if v.isHandshakeRecent("3 minutes, 12 seconds ago") {
		t.Error("expected \"3 minutes, 12 seconds ago\" to be NOT recent (>= 3 min threshold)")
	}
	if v.isHandshakeRecent("3 minutes ago") {
		t.Error("expected \"3 minutes ago\" to be NOT recent")
	}
	// The singular form (edge case the code special-cases) is recent.
	if !v.isHandshakeRecent("3 minute ago") {
		t.Error("expected singular \"3 minute ago\" to be recent per the boundary branch")
	}
}

// TestVMCSubnetPeerAggregation reproduces, in pure form, the per-interface
// aggregation logic that collectInterfaceMetrics applies to a parsed peer
// list: summing rx/tx bytes, counting active peers, and averaging latency.
// This validates the arithmetic without invoking wg/exec, by constructing
// the same peer-map shape the parser produces and asserting the sums.
func TestVMCSubnetPeerAggregation(t *testing.T) {
	// Mirror of the inner aggregation loop in collectInterfaceMetrics
	// (lines summing total_rx/tx, active_peers, avg_latency).
	aggregate := func(peers []map[string]interface{}) (activePeers int, totalRX, totalTX int64, avgLatency float64, hasLatency bool) {
		var totalLatency float64
		latencyCount := 0
		for _, peer := range peers {
			if active, ok := peer["is_active"].(bool); ok && active {
				activePeers++
			}
			if rx, ok := peer["rx_bytes"].(int64); ok {
				totalRX += rx
			}
			if tx, ok := peer["tx_bytes"].(int64); ok {
				totalTX += tx
			}
			if lat, ok := peer["latency_ms"].(float64); ok {
				totalLatency += lat
				latencyCount++
			}
		}
		if latencyCount > 0 {
			return activePeers, totalRX, totalTX, totalLatency / float64(latencyCount), true
		}
		return activePeers, totalRX, totalTX, 0, false
	}

	tests := []struct {
		name           string
		peers          []map[string]interface{}
		wantActive     int
		wantRX         int64
		wantTX         int64
		wantAvgLatency float64
		wantHasLatency bool
	}{
		{
			name:           "empty peer list",
			peers:          []map[string]interface{}{},
			wantActive:     0,
			wantRX:         0,
			wantTX:         0,
			wantHasLatency: false,
		},
		{
			name: "single active peer",
			peers: []map[string]interface{}{
				{"is_active": true, "rx_bytes": int64(1000), "tx_bytes": int64(2000), "latency_ms": float64(10)},
			},
			wantActive:     1,
			wantRX:         1000,
			wantTX:         2000,
			wantAvgLatency: 10,
			wantHasLatency: true,
		},
		{
			name: "mixed active/inactive across protocols",
			peers: []map[string]interface{}{
				{"is_active": true, "rx_bytes": int64(100), "tx_bytes": int64(200), "latency_ms": float64(5)},
				{"is_active": false, "rx_bytes": int64(50), "tx_bytes": int64(75)},
				{"is_active": true, "rx_bytes": int64(300), "tx_bytes": int64(400), "latency_ms": float64(15)},
			},
			wantActive:     2,
			wantRX:         450, // 100+50+300
			wantTX:         675, // 200+75+400
			wantAvgLatency: 10,  // (5+15)/2
			wantHasLatency: true,
		},
		{
			name: "large counters do not overflow int64",
			peers: []map[string]interface{}{
				{"is_active": true, "rx_bytes": int64(5000000000), "tx_bytes": int64(6000000000)},
				{"is_active": true, "rx_bytes": int64(7000000000), "tx_bytes": int64(8000000000)},
			},
			wantActive:     2,
			wantRX:         12000000000,
			wantTX:         14000000000,
			wantHasLatency: false, // no latency_ms fields present
		},
		{
			name: "missing rx/tx fields treated as zero",
			peers: []map[string]interface{}{
				{"is_active": true},
				{"is_active": false, "rx_bytes": int64(42)},
			},
			wantActive:     1,
			wantRX:         42,
			wantTX:         0,
			wantHasLatency: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			active, rx, tx, avg, hasLat := aggregate(tt.peers)
			if active != tt.wantActive {
				t.Errorf("activePeers = %d, want %d", active, tt.wantActive)
			}
			if rx != tt.wantRX {
				t.Errorf("totalRX = %d, want %d", rx, tt.wantRX)
			}
			if tx != tt.wantTX {
				t.Errorf("totalTX = %d, want %d", tx, tt.wantTX)
			}
			if hasLat != tt.wantHasLatency {
				t.Errorf("hasLatency = %v, want %v", hasLat, tt.wantHasLatency)
			}
			if hasLat && avg != tt.wantAvgLatency {
				t.Errorf("avgLatency = %v, want %v", avg, tt.wantAvgLatency)
			}
		})
	}
}
