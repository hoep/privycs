package main

import (
	"math/rand"
	"strconv"
	"time"
)

// LoadGenMessage is a local mirror of the gateway's GatewayMessage envelope.
// It is defined here (rather than imported) so the load harness stays a
// self-contained package that cannot accidentally pull gateway internals in.
// The JSON tags MUST match cmd/gateway/message_protocol.go exactly.
type LoadGenMessage struct {
	Type      string                 `json:"type"`
	AgentID   string                 `json:"agent_id"`
	Timestamp time.Time              `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
	RequestID string                 `json:"request_id,omitempty"`
}

// buildAuthMessage constructs the first message an agent sends after dialing.
// The gateway's handleAgentAuth reads agent_id/token/location/version/build_number
// from Data and binds the connection identity to the agent_id inside the token.
func buildAuthMessage(agentID, token, location, version, buildNumber string) LoadGenMessage {
	return LoadGenMessage{
		Type:      "auth",
		AgentID:   agentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"agent_id":     agentID,
			"token":        token,
			"location":     location,
			"version":      version,
			"build_number": buildNumber,
		},
	}
}

// buildMetricsMessage constructs an agent_metrics report matching the shape the
// gateway's handleAgentMetrics consumes. It carries all three sub-objects the real
// agent sends so the load exercises EVERY hot write path:
//   - "system"  -> WriteSystemMetrics  (system_metrics_timeseries)
//   - "network" -> WriteNetworkMetrics (network_metrics_timeseries, one row/iface)
//   - "vpn"     -> writeAgentMetricsVPNData (wireguard_metrics_timeseries, one
//     interface-level row + one row PER PEER — the hottest table).
//
// Values are jittered around a plausible baseline so parsing/aggregation runs for real.
func buildMetricsMessage(agentID, location, vpnIface string, peerKeys []string) LoadGenMessage {
	now := time.Now()
	cpu := 5 + randF64()*40                   // 5-45%
	memTotal := int64(8 * 1024 * 1024 * 1024) // 8 GiB
	memUsedPct := 20 + randF64()*50           // 20-70%
	memUsed := int64(float64(memTotal) * memUsedPct / 100.0)
	return LoadGenMessage{
		Type:      "metrics",
		AgentID:   agentID,
		Timestamp: now,
		Data: map[string]interface{}{
			"metric_type": "agent_metrics",
			"timestamp":   now.Unix(),
			"agent_id":    agentID,
			"location":    location,
			"system": map[string]interface{}{
				"cpu_usage":      cpu,
				"memory_usage":   memUsedPct,
				"memory_total":   memTotal,
				"memory_used":    memUsed,
				"load_average":   0.2 + randF64()*2.0,
				"process_count":  120 + randIntn(80),
				"uptime_seconds": 3600 + randIntn(86400),
			},
			"network": buildNetworkObject(vpnIface),
			"vpn":     buildVPNObject(vpnIface, peerKeys),
		},
	}
}

// buildNetworkObject drives the gateway's WriteNetworkMetrics path
// (network_metrics_timeseries: one row per interface). Keys mirror the real agent
// collector: interfaces[].{name, bytes_received, bytes_sent, packets_received,
// packets_sent, is_up, speed_mbps}. A missing "name" is silently skipped gateway-side.
func buildNetworkObject(vpnIface string) map[string]interface{} {
	mkIface := func(name string) map[string]interface{} {
		return map[string]interface{}{
			"name":             name,
			"bytes_received":   randI63n(5_000_000_000),
			"bytes_sent":       randI63n(5_000_000_000),
			"packets_received": randI63n(50_000_000),
			"packets_sent":     randI63n(50_000_000),
			"is_up":            true,
			"speed_mbps":       1000,
		}
	}
	return map[string]interface{}{
		"interfaces": []interface{}{
			mkIface("eth0"),
			mkIface(vpnIface),
		},
	}
}

// buildVPNObject drives the gateway's writeAgentMetricsVPNData path. It emits one
// VPN interface carrying len(peerKeys) peers, so the gateway writes one
// interface-level row (NULL peer) plus one row PER PEER into
// wireguard_metrics_timeseries — the highest-cardinality write table, scaling with
// --peers-per-agent. Keys mirror the real agent: interfaces[].{name, connected_peers,
// total_peers, bytes_received, bytes_sent, latency_ms, peers[].{peer_public_key,
// bytes_received, bytes_sent, handshake_ago, latency_ms, is_active}}. A peer without
// a "peer_public_key" is silently skipped gateway-side.
func buildVPNObject(ifaceName string, peerKeys []string) map[string]interface{} {
	peers := make([]interface{}, 0, len(peerKeys))
	for _, pk := range peerKeys {
		peers = append(peers, map[string]interface{}{
			"peer_public_key": pk,
			"bytes_received":  randI63n(50_000_000),
			"bytes_sent":      randI63n(50_000_000),
			"handshake_ago":   strconv.Itoa(1+randIntn(60)) + "s",
			"latency_ms":      1 + randF64()*40,
			"is_active":       true,
		})
	}
	return map[string]interface{}{
		"interfaces": []interface{}{
			map[string]interface{}{
				"name":            ifaceName,
				"connected_peers": len(peerKeys),
				"total_peers":     len(peerKeys),
				"bytes_received":  randI63n(5_000_000_000),
				"bytes_sent":      randI63n(5_000_000_000),
				"latency_ms":      1 + randF64()*20,
				"peers":           peers,
			},
		},
	}
}

// buildHeartbeatMessage constructs the lightweight liveness ping.
func buildHeartbeatMessage(agentID string) LoadGenMessage {
	return LoadGenMessage{
		Type:      "heartbeat",
		AgentID:   agentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"status": "alive",
		},
	}
}

// buildSuricataAlertMessage constructs a synthetic IDS alert. The gateway's
// handleSuricataAlertEvent requires a top-level agent_id, a recent Timestamp,
// and non-empty src_ip + signature in Data.
func buildSuricataAlertMessage(agentID string) LoadGenMessage {
	now := time.Now()
	return LoadGenMessage{
		Type:      "suricata_alert",
		AgentID:   agentID,
		Timestamp: now,
		Data: map[string]interface{}{
			"event_type": "alert",
			"src_ip":     randomTestIP(),
			"dest_ip":    "10.8.0.1",
			"src_port":   float64(1024 + randIntn(60000)),
			"dest_port":  float64(443),
			"proto":      "TCP",
			"signature":  "LOADTEST synthetic alert",
			"category":   "Loadtest Synthetic Traffic",
			"severity":   "3",
			"action":     "allowed",
		},
	}
}

// randomTestIP returns an IP inside the TEST-NET-3 documentation range
// (203.0.113.0/24, RFC 5737) so synthetic alerts can never look like a real
// routable source and can be trivially filtered/purged after a load run.
func randomTestIP() string {
	return "203.0.113." + strconv.Itoa(1+randIntn(254))
}

// The harness generates synthetic metric values (traffic counters, latencies, jitter)
// with math/rand. These are load-shaping numbers, never secrets, so the weak generator
// is appropriate. Centralizing the calls keeps the gosec G404 suppression to these
// three sites instead of every call site.
func randF64() float64       { return rand.Float64() } // #nosec G404 -- synthetic load value, not security-sensitive
func randI63n(n int64) int64 { return rand.Int63n(n) } // #nosec G404 -- synthetic load value, not security-sensitive
func randIntn(n int) int     { return rand.Intn(n) }   // #nosec G404 -- synthetic load value, not security-sensitive
