package main

// Coverage for cmd/gateway/websocket_wireguard_sync.go pure helpers and the
// handleWireGuardSync / convertToInterfaceSyncPayload entry points.
//
// handleWireGuardSync ultimately calls g.storeEncryptedInterface which
// requires a real *sql.DB; here we only exercise the branches that return
// BEFORE that DB call (payload conversion failure, agent ID mismatch) plus
// the "db manager not available" branch (dbManager left nil), all of which
// are void/log-only so we assert "does not panic".

import (
	"testing"
	"time"
)

// TestP2WebsWireSyncIpv4PrefixOf covers the pure prefix-extraction helper
// across dual-stack, IPv4-only, no-mask and empty inputs.
func TestP2WebsWireSyncIpv4PrefixOf(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want int
	}{
		{"dual_stack", "10.0.0.1/24,fd00::1/64", 24},
		{"ipv4_only", "192.168.1.5/32", 32},
		{"ipv6_only_no_v4", "fd00::1/64", -1},
		{"empty", "", -1},
		{"v4_no_mask", "10.0.0.1", -1},
		{"whitespace_padded", " 10.1.1.1/16 , fd00::2/64 ", 16},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ipv4PrefixOf(tt.in)
			if got != tt.want {
				t.Errorf("ipv4PrefixOf(%q) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

// TestP2WebsWireSyncWarnIfSubnetMaskShrankNoPanic exercises both the "shrink"
// path (which logs + attempts LogSystemEvent, safe with a nil dbManager) and
// the "no shrink / new interface" no-op path. Since the function returns
// nothing, we assert it completes without panicking.
func TestP2WebsWireSyncWarnIfSubnetMaskShrankNoPanic(t *testing.T) {
	g := &Gateway{}

	// Shrink: /24 -> /32 should NOT panic even though dbManager is nil
	// (LogSystemEvent guards on nil dbManager internally).
	g.warnIfSubnetMaskShrank("agent-1", "wg0", "10.0.0.1/24", "10.0.0.1/32")

	// Growth: /32 -> /24 is not a shrink, early return.
	g.warnIfSubnetMaskShrank("agent-1", "wg0", "10.0.0.1/32", "10.0.0.1/24")

	// No IPv4 present at all in either side.
	g.warnIfSubnetMaskShrank("agent-1", "wg0", "fd00::1/64", "fd00::2/64")

	// Empty prior (new interface) - oldMask <= 0, early return.
	g.warnIfSubnetMaskShrank("agent-1", "wg0", "", "10.0.0.1/24")
}

// TestP2WebsWireSyncConvertToInterfaceSyncPayloadRoundTrip verifies the
// map -> struct conversion preserves scalar and slice fields correctly.
func TestP2WebsWireSyncConvertToInterfaceSyncPayloadRoundTrip(t *testing.T) {
	data := map[string]interface{}{
		"agent_id":       "agent-42",
		"interface_name": "wg0",
		"interface_type": "server",
		"listen_port":    51820,
		"public_key":     "pubkey-abc",
		"address":        []interface{}{"10.0.0.1/24"},
		"dns":            []interface{}{"1.1.1.1"},
		"mtu":            1420,
		"status":         "active",
	}

	payload, err := convertToInterfaceSyncPayload(data)
	if err != nil {
		t.Fatalf("convertToInterfaceSyncPayload returned error: %v", err)
	}
	if payload.AgentID != "agent-42" {
		t.Errorf("AgentID = %q, want %q", payload.AgentID, "agent-42")
	}
	if payload.InterfaceName != "wg0" {
		t.Errorf("InterfaceName = %q, want %q", payload.InterfaceName, "wg0")
	}
	if payload.ListenPort == nil || *payload.ListenPort != 51820 {
		t.Errorf("ListenPort = %v, want 51820", payload.ListenPort)
	}
	if len(payload.Address) != 1 || payload.Address[0] != "10.0.0.1/24" {
		t.Errorf("Address = %v, want [10.0.0.1/24]", payload.Address)
	}
	if payload.MTU != 1420 {
		t.Errorf("MTU = %d, want 1420", payload.MTU)
	}
}

// TestP2WebsWireSyncConvertToInterfaceSyncPayloadUnmarshalable verifies an
// error is returned (not a panic) when a value cannot be JSON-marshaled.
func TestP2WebsWireSyncConvertToInterfaceSyncPayloadUnmarshalable(t *testing.T) {
	data := map[string]interface{}{
		"agent_id": make(chan int), // channels cannot be marshaled to JSON
	}

	_, err := convertToInterfaceSyncPayload(data)
	if err == nil {
		t.Fatal("expected error for unmarshalable value, got nil")
	}
}

// TestP2WebsWireSyncHandleWireGuardSyncAgentIDMismatchNoPanic verifies that
// when the payload's agent_id does not match the connection's agent ID, the
// handler logs and returns early (before ever touching the DB), and does
// not panic.
func TestP2WebsWireSyncHandleWireGuardSyncAgentIDMismatchNoPanic(t *testing.T) {
	g := &Gateway{} // dbManager intentionally nil - must not be reached
	agent := &AgentConnection{ID: "agent-real"}

	msg := GatewayMessage{
		Type:    "wireguard_sync",
		AgentID: "agent-real",
		Data: map[string]interface{}{
			"agent_id":       "agent-imposter", // mismatch triggers early return
			"interface_name": "wg0",
		},
		Timestamp: time.Now(),
	}

	g.handleWireGuardSync(agent, msg)
}

// TestP2WebsWireSyncHandleWireGuardSyncBadPayloadNoPanic verifies the
// malformed-payload branch (JSON conversion failure) returns without
// panicking and without reaching the DB layer.
func TestP2WebsWireSyncHandleWireGuardSyncBadPayloadNoPanic(t *testing.T) {
	g := &Gateway{}
	agent := &AgentConnection{ID: "agent-1"}

	msg := GatewayMessage{
		Type:    "wireguard_sync",
		AgentID: "agent-1",
		Data: map[string]interface{}{
			"agent_id": make(chan int),
		},
		Timestamp: time.Now(),
	}

	g.handleWireGuardSync(agent, msg)
}

// TestP2WebsWireSyncHandleWireGuardSyncNilDBManagerNoPanic verifies that a
// well-formed, matching payload still does not panic even though
// g.dbManager is nil (storeEncryptedInterface's own nil guard fires and the
// error is only logged).
func TestP2WebsWireSyncHandleWireGuardSyncNilDBManagerNoPanic(t *testing.T) {
	g := &Gateway{}
	agent := &AgentConnection{ID: "agent-9"}

	msg := GatewayMessage{
		Type:    "wireguard_sync",
		AgentID: "agent-9",
		Data: map[string]interface{}{
			"agent_id":       "agent-9",
			"interface_name": "wg0",
			"address":        []interface{}{"10.0.0.1/24"},
		},
		Timestamp: time.Now(),
	}

	g.handleWireGuardSync(agent, msg)
}
