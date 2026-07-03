package main

// Coverage tests for cmd/gateway/websocket_ipsec_client_connected_handler.go.
//
// This file exercises the cleanly-testable surface of the IPSec
// client-connected/disconnected handler set:
//
//   - calculateNamespaceIPFromSubnet : pure CIDR -> namespace-IP builder
//   - broadcastIPSecClientConnected  : message assembly + fan-out to 0 clients
//   - broadcastIPSecClientDisconnected
//   - handleIPSecClientConnected     : early validation + DB-lookup error path
//   - handleIPSecClientDisconnected  : early validation + DB-lookup error path
//   - loadIPSecConnectionPushDNS      : error-tolerant nil return
//   - storeIPSecConnectionEvent       : DB-error-tolerant audit write
//   - logIPSecAutoRoutingEvent        : DB-error-tolerant event write
//
// The live WebSocket / agent-connection routing (routing-command dispatch,
// dynamic exit selection, overlay setup) is system-bound and intentionally
// NOT covered here. Every identifier is prefixed "UcWsIpsecConn" to avoid
// clashing with existing helpers.

import (
	"context"
	"sync"
	"testing"
)

// ucWsIpsecConnGateway builds a Gateway with just enough wiring for the
// broadcast / handler error paths: a sqlmock-backed DB manager (so GetDB()
// never returns nil) and an empty browser-client set (so broadcasts fan out
// to zero clients without needing a real WebSocket fixture).
func ucWsIpsecConnGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{
		dbManager:             newSQLMockDBManager(t),
		browserClients:        map[*BrowserClient]bool{},
		browserClientsMutex:   sync.RWMutex{},
		agents:                map[string]*AgentConnection{},
		ipsecDisconnectTimers: make(map[int]*ipsecPendingDisconnect),
	}
}

func TestUcWsIpsecConnCalculateNamespaceIPFromSubnet(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		subnet string
		want   string
	}{
		// Documented example from the source godoc: base+2.
		{"documented_slash28", "10.200.130.32/28", "10.200.130.34"},
		{"slash24_base_plus_two", "10.0.0.0/24", "10.0.0.2"},
		{"whitespace_trimmed", "  10.1.2.0/24  ", "10.1.2.2"},
		{"empty_returns_empty", "", ""},
		{"blank_whitespace_returns_empty", "   ", ""},
		{"invalid_cidr_returns_empty", "not-a-cidr", ""},
		{"missing_mask_returns_empty", "10.0.0.0", ""},
		// IPv6 has no To4() form -> empty string.
		{"ipv6_returns_empty", "fd00::/64", ""},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := calculateNamespaceIPFromSubnet(tc.subnet)
			if got != tc.want {
				t.Fatalf("calculateNamespaceIPFromSubnet(%q) = %q, want %q", tc.subnet, got, tc.want)
			}
		})
	}
}

// TestUcWsIpsecConnBroadcastConnected verifies the connected broadcast builds
// and fans out its message without panicking when there are no browser
// clients registered.
func TestUcWsIpsecConnBroadcastConnected(t *testing.T) {
	t.Parallel()
	g := ucWsIpsecConnGateway(t)
	// Must not panic with zero registered clients.
	g.broadcastIPSecClientConnected(42, "ipsShield1", "user@example.com", "10.100.126.5", "agent-1")
}

func TestUcWsIpsecConnBroadcastDisconnected(t *testing.T) {
	t.Parallel()
	g := ucWsIpsecConnGateway(t)
	g.broadcastIPSecClientDisconnected(42, "ipsShield1", "10.100.126.5", "agent-1")
}

// TestUcWsIpsecConnHandleConnectedValidation pins the two early-return guards
// of handleIPSecClientConnected: a missing connection_name or a missing
// client_virtual_ip must abort before any DB work.
func TestUcWsIpsecConnHandleConnectedValidation(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		data map[string]interface{}
	}{
		{"empty_data", map[string]interface{}{}},
		{"missing_connection_name", map[string]interface{}{
			"client_virtual_ip": "10.100.126.5",
		}},
		{"missing_virtual_ip", map[string]interface{}{
			"connection_name": "ipsShield1",
		}},
		{"blank_both", map[string]interface{}{
			"connection_name":   "",
			"client_virtual_ip": "",
		}},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := ucWsIpsecConnGateway(t)
			agent := &AgentConnection{ID: "agent-validation"}
			// Returns cleanly; no panic and no DB expectation consumed.
			g.handleIPSecClientConnected(agent, GatewayMessage{Data: tc.data})
		})
	}
}

// TestUcWsIpsecConnHandleConnectedDBError drives handleIPSecClientConnected
// past validation with valid fields; the sqlmock DB has no expectations, so
// the connection-match query fails and the handler logs + returns without
// panicking. The "-bypass-" connection name also exercises the base-interface
// resolution branch.
func TestUcWsIpsecConnHandleConnectedDBError(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		data map[string]interface{}
	}{
		{"plain_name", map[string]interface{}{
			"connection_name":   "ipsShield1",
			"remote_id":         "user@example.com",
			"client_virtual_ip": "10.100.126.5",
		}},
		{"bypass_name_resolved", map[string]interface{}{
			"connection_name":        "ipsShield1-bypass-user-example-com",
			"remote_id":              "CN=workstation-shielded",
			"client_virtual_ip":      "10.100.126.7",
			"client_virtual_ip_ipv6": "fd00:126::7",
			"remote_address":         "203.0.113.9",
		}},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := ucWsIpsecConnGateway(t)
			agent := &AgentConnection{ID: "agent-dberr"}
			g.handleIPSecClientConnected(agent, GatewayMessage{Data: tc.data})
		})
	}
}

// TestUcWsIpsecConnHandleDisconnectedValidation pins the single early-return
// guard of handleIPSecClientDisconnected: a missing connection_name aborts.
func TestUcWsIpsecConnHandleDisconnectedValidation(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		data map[string]interface{}
	}{
		{"empty_data", map[string]interface{}{}},
		{"blank_connection_name", map[string]interface{}{"connection_name": ""}},
		{"only_vip", map[string]interface{}{"client_virtual_ip": "10.100.126.5"}},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := ucWsIpsecConnGateway(t)
			agent := &AgentConnection{ID: "agent-disc-validation"}
			g.handleIPSecClientDisconnected(agent, GatewayMessage{Data: tc.data})
		})
	}
}

// TestUcWsIpsecConnHandleDisconnectedDBError drives the disconnect handler past
// validation; the sqlmock DB has no expectations so the multi-strategy lookup
// fails and the handler logs + returns without starting a teardown timer.
func TestUcWsIpsecConnHandleDisconnectedDBError(t *testing.T) {
	t.Parallel()
	g := ucWsIpsecConnGateway(t)
	agent := &AgentConnection{ID: "agent-disc-dberr"}
	g.handleIPSecClientDisconnected(agent, GatewayMessage{Data: map[string]interface{}{
		"connection_name":   "ipsShield1-bypass-user-example-com",
		"remote_id":         "user@example.com",
		"client_virtual_ip": "10.100.126.5",
	}})

	// No teardown timer should have been registered for a failed lookup.
	g.ipsecDisconnectMu.Lock()
	n := len(g.ipsecDisconnectTimers)
	g.ipsecDisconnectMu.Unlock()
	if n != 0 {
		t.Fatalf("expected no disconnect timers after failed lookup, got %d", n)
	}
}

// TestUcWsIpsecConnLoadPushDNSErrorNil verifies loadIPSecConnectionPushDNS
// returns nil (never blocks routing) when the underlying query errors.
func TestUcWsIpsecConnLoadPushDNSErrorNil(t *testing.T) {
	t.Parallel()
	g := ucWsIpsecConnGateway(t)
	if dns := g.loadIPSecConnectionPushDNS(context.Background(), 123); dns != nil {
		t.Fatalf("expected nil push-DNS on query error, got %v", dns)
	}
}

// TestUcWsIpsecConnStoreConnectionEventNoPanic exercises the audit-store path
// with a DB that errors on every query; the function must swallow the error
// (logged Warning) and not panic. Both branches of the interfaceID resolution
// are covered.
func TestUcWsIpsecConnStoreConnectionEventNoPanic(t *testing.T) {
	t.Parallel()
	g := ucWsIpsecConnGateway(t)

	// interfaceID > 0 : uses the provided id directly.
	g.storeIPSecConnectionEvent("connected", 7, 3, "ipsShield1", "agent-x",
		"user@example.com", "ipsShield1", "203.0.113.9", "10.100.126.5")

	// interfaceID == 0 : triggers the name/agent lookup branch (which also errors).
	g.storeIPSecConnectionEvent("disconnected", 7, 0, "ipsShield1", "agent-x",
		"user@example.com", "ipsShield1", "", "10.100.126.5")
}

// TestUcWsIpsecConnLogAutoRoutingEventNoPanic exercises the routing-event
// logger against an erroring DB; it must log and return without panic.
func TestUcWsIpsecConnLogAutoRoutingEventNoPanic(t *testing.T) {
	t.Parallel()
	g := ucWsIpsecConnGateway(t)
	g.logIPSecAutoRoutingEvent(context.Background(), "agent-x", 7, 11, "wireguard", "manual")
}
