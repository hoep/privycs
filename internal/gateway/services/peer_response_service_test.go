package services

import (
	"database/sql"
	"reflect"
	"testing"
	"time"
)

func TestBuildPeerBaseResponse_Keys(t *testing.T) {
	row := PeerRow{
		ID: 5, PeerName: "p1", PublicKey: "PUB", AllowedIPsRaw: `["10.0.0.1/32"]`,
		PeerType: "laptop", InterfaceRole: "routing",
		WgInterfaceIP:       sql.NullString{String: "10.0.0.1", Valid: true},
		PeerNetworks:        sql.NullString{String: "10.1.0.0/24", Valid: true},
		ServerNetworks:      sql.NullString{String: "10.2.0.0/24", Valid: true},
		Endpoint:            sql.NullString{String: "1.2.3.4:51820", Valid: true},
		PersistentKeepalive: 25, InterfaceID: 7, InterfaceName: "wg0", AgentID: "agent-1",
		InterfaceStatus: "active", IsConnected: true, InConfigFile: true,
		TransferRx: 100, TransferTx: 200, LatencyMs: 1.5, HealthStatus: "healthy",
		DNSOnly: false, InterfaceAddress: "10.0.0.0/24",
	}
	got := BuildPeerBaseResponse(row)

	wantKeys := []string{
		"id", "peer_name", "peer_type", "public_key", "allowed_ips", "client_allowed_ips",
		"wg_interface_ip", "peer_networks", "server_networks", "endpoint",
		"persistent_keepalive", "user_id", "created_at", "updated_at", "interface_id",
		"interface_name", "agent_id", "interface_status", "is_connected", "in_config_file",
		"last_handshake_time", "transfer_rx", "transfer_tx", "latency_ms", "health_status",
		"interface_role", "expires_at", "dns_only",
	}
	if len(got) != len(wantKeys) {
		t.Fatalf("got %d keys, want %d: %v", len(got), len(wantKeys), keysOf(got))
	}
	for _, k := range wantKeys {
		if _, ok := got[k]; !ok {
			t.Errorf("missing key %q", k)
		}
	}
	// must NOT include the handler-specific keys
	for _, k := range []string{"mtu_warning", "obfuscation_overrides"} {
		if _, ok := got[k]; ok {
			t.Errorf("base map must not contain handler-specific key %q", k)
		}
	}
	// spot-check value mapping + the NullString -> .String unwrap
	if got["id"] != 5 || got["wg_interface_ip"] != "10.0.0.1" || got["endpoint"] != "1.2.3.4:51820" {
		t.Errorf("value mapping wrong: %+v", got)
	}
	if !reflect.DeepEqual(got["allowed_ips"], []string{"10.0.0.1/32"}) {
		t.Errorf("allowed_ips = %#v", got["allowed_ips"])
	}
}

func TestBuildPeerBaseResponse_ExpiresAt(t *testing.T) {
	// invalid -> nil
	got := BuildPeerBaseResponse(PeerRow{})
	if got["expires_at"] != nil {
		t.Errorf("invalid ExpiresAt must map to nil, got %v", got["expires_at"])
	}
	// valid -> the time
	ts := time.Date(2027, 1, 2, 3, 4, 5, 0, time.UTC)
	got2 := BuildPeerBaseResponse(PeerRow{ExpiresAt: sql.NullTime{Time: ts, Valid: true}})
	if got2["expires_at"] != ts {
		t.Errorf("valid ExpiresAt must map to the time, got %v", got2["expires_at"])
	}
}

func keysOf(m map[string]interface{}) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	return ks
}
