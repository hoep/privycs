package main

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// UcWsOvOverlayMapStatusCase describes one input/output expectation for
// mapOvpnStatusToHealth.
type UcWsOvOverlayMapStatusCase struct {
	name        string
	status      string
	namespaceUp bool
	openvpnUp   bool
	want        value_objects.HealthStatus
}

// TestUcWsOvOverlayMapStatusToHealth exercises the pure status->health mapper
// across every branch of its decision tree.
func TestUcWsOvOverlayMapStatusToHealth(t *testing.T) {
	cases := []UcWsOvOverlayMapStatusCase{
		{"active-both-up", "active", true, true, value_objects.Healthy},
		{"starting", "starting", true, true, value_objects.Degraded},
		{"stopping", "stopping", true, true, value_objects.Degraded},
		{"stopping-links-down-still-degraded", "stopping", false, false, value_objects.Degraded},
		{"error", "error", true, true, value_objects.Unreachable},
		{"active-namespace-down", "active", false, true, value_objects.Unreachable},
		{"active-openvpn-down", "active", true, false, value_objects.Unreachable},
		{"inactive-links-up-unknown", "inactive", true, true, value_objects.Unknown},
		{"empty-status-links-up-unknown", "", true, true, value_objects.Unknown},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := mapOvpnStatusToHealth(tc.status, tc.namespaceUp, tc.openvpnUp)
			if got != tc.want {
				t.Fatalf("mapOvpnStatusToHealth(%q, %v, %v) = %q, want %q",
					tc.status, tc.namespaceUp, tc.openvpnUp, got, tc.want)
			}
		})
	}
}

// TestUcWsOvOverlayMapStatusToHealthResultValid confirms the mapper only ever
// returns valid HealthStatus value objects.
func TestUcWsOvOverlayMapStatusToHealthResultValid(t *testing.T) {
	inputs := []string{"active", "starting", "stopping", "error", "inactive", "weird", ""}
	for _, s := range inputs {
		for _, nsUp := range []bool{true, false} {
			for _, ovpnUp := range []bool{true, false} {
				got := mapOvpnStatusToHealth(s, nsUp, ovpnUp)
				if !got.IsValid() {
					t.Fatalf("mapOvpnStatusToHealth(%q,%v,%v) returned invalid status %q",
						s, nsUp, ovpnUp, got)
				}
			}
		}
	}
}

// TestUcWsOvOverlayExitStatusUpdateRoundTrip verifies the exit status payload
// serializes and deserializes without loss and honors omitempty on optionals.
func TestUcWsOvOverlayExitStatusUpdateRoundTrip(t *testing.T) {
	orig := OvpnOverlayExitStatusUpdate{
		ExitID:        7,
		ExitName:      "us-east",
		ProviderID:    3,
		Status:        "active",
		NamespaceUp:   true,
		OpenVPNUp:     true,
		TunnelIP:      "10.9.0.2",
		LatencyMs:     42,
		BytesReceived: 1024,
		BytesSent:     2048,
		LastError:     "",
		Namespace:     "ns-ovpn-us-east",
		VethHost:      "veth-h",
		VethNamespace: "veth-ns",
		VethSubnet:    "10.200.0.0/30",
	}

	raw, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	var back OvpnOverlayExitStatusUpdate
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if back != orig {
		t.Fatalf("round-trip mismatch:\n got  %+v\n want %+v", back, orig)
	}

	// LastError is empty and tagged omitempty, so it must not appear in the JSON.
	var generic map[string]interface{}
	if err := json.Unmarshal(raw, &generic); err != nil {
		t.Fatalf("generic unmarshal failed: %v", err)
	}
	if _, present := generic["last_error"]; present {
		t.Fatalf("expected last_error to be omitted when empty, JSON=%s", raw)
	}
	if _, present := generic["exit_id"]; !present {
		t.Fatalf("expected exit_id to be present, JSON=%s", raw)
	}
}

// TestUcWsOvOverlayExitStatusUpdateDecodeFromAgentJSON validates that a payload
// shaped like an agent report decodes onto the correct fields.
func TestUcWsOvOverlayExitStatusUpdateDecodeFromAgentJSON(t *testing.T) {
	payload := `{
		"exit_id": 11,
		"exit_name": "eu-central",
		"provider_id": 2,
		"status": "starting",
		"namespace_up": true,
		"openvpn_up": false,
		"tunnel_ip": "10.9.0.5",
		"latency_ms": 88,
		"bytes_rx": 500,
		"bytes_tx": 900,
		"namespace": "ns-ovpn-eu-central",
		"veth_host": "vh0",
		"veth_namespace": "vn0",
		"veth_subnet": "10.201.0.0/30"
	}`

	var upd OvpnOverlayExitStatusUpdate
	if err := json.Unmarshal([]byte(payload), &upd); err != nil {
		t.Fatalf("decode failed: %v", err)
	}

	if upd.ExitID != 11 || upd.ExitName != "eu-central" || upd.ProviderID != 2 {
		t.Fatalf("identity fields wrong: %+v", upd)
	}
	if upd.Status != "starting" || !upd.NamespaceUp || upd.OpenVPNUp {
		t.Fatalf("state fields wrong: %+v", upd)
	}
	if upd.BytesReceived != 500 || upd.BytesSent != 900 || upd.LatencyMs != 88 {
		t.Fatalf("metric fields wrong: %+v", upd)
	}
	if upd.Namespace != "ns-ovpn-eu-central" || upd.VethSubnet != "10.201.0.0/30" {
		t.Fatalf("namespace fields wrong: %+v", upd)
	}

	// The decoded status should map to Degraded via the pure mapper.
	if got := mapOvpnStatusToHealth(upd.Status, upd.NamespaceUp, upd.OpenVPNUp); got != value_objects.Degraded {
		t.Fatalf("expected Degraded for starting exit, got %q", got)
	}
}

// TestUcWsOvOverlaySyncMessageRoundTrip verifies the full-sync envelope
// preserves its agent id, timestamp and nested exits through JSON.
func TestUcWsOvOverlaySyncMessageRoundTrip(t *testing.T) {
	ts := time.Date(2026, time.July, 2, 10, 30, 0, 0, time.UTC)
	orig := OvpnOverlaySyncMessage{
		AgentID: "agent-abc",
		Exits: []OvpnOverlayExitStatusUpdate{
			{ExitID: 1, ExitName: "a", Status: "active", NamespaceUp: true, OpenVPNUp: true},
			{ExitID: 2, ExitName: "b", Status: "error"},
		},
		Timestamp: ts,
	}

	raw, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	var back OvpnOverlaySyncMessage
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if back.AgentID != orig.AgentID {
		t.Fatalf("agent id mismatch: got %q want %q", back.AgentID, orig.AgentID)
	}
	if !back.Timestamp.Equal(orig.Timestamp) {
		t.Fatalf("timestamp mismatch: got %v want %v", back.Timestamp, orig.Timestamp)
	}
	if len(back.Exits) != 2 {
		t.Fatalf("expected 2 exits, got %d", len(back.Exits))
	}
	if back.Exits[0] != orig.Exits[0] || back.Exits[1] != orig.Exits[1] {
		t.Fatalf("exit slice mismatch:\n got  %+v\n want %+v", back.Exits, orig.Exits)
	}
}

// TestUcWsOvOverlaySyncActiveComputation reproduces the isActive derivation used
// by the sync/status handlers to ensure the boolean logic stays consistent with
// the health mapper.
func TestUcWsOvOverlaySyncActiveComputation(t *testing.T) {
	type row struct {
		status      string
		namespaceUp bool
		openvpnUp   bool
		wantActive  bool
	}
	rows := []row{
		{"active", true, true, true},
		{"active", true, false, false},
		{"active", false, true, false},
		{"starting", true, true, false},
		{"error", true, true, false},
	}
	for _, r := range rows {
		isActive := r.status == "active" && r.namespaceUp && r.openvpnUp
		if isActive != r.wantActive {
			t.Fatalf("isActive(%q,%v,%v)=%v want %v",
				r.status, r.namespaceUp, r.openvpnUp, isActive, r.wantActive)
		}
		// When active, the mapper must agree the exit is Healthy.
		if isActive && mapOvpnStatusToHealth(r.status, r.namespaceUp, r.openvpnUp) != value_objects.Healthy {
			t.Fatalf("active exit not mapped Healthy for %+v", r)
		}
	}
}
