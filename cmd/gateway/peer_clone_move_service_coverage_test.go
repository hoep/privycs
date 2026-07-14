package main

// Coverage tests for peer_clone_move_service.go (WS5 monolith grind).
//
// Scope: the pure helpers (mapKeys, parseInterfacePrefixes, remapPeerIPs)
// plus the sqlmock-driven DB readers (loadSourcePeer, collectUsedIPs,
// loadTargetInterface). The agent-first orchestrators (executePeerCloneMove,
// processOnePeer, copyPeerRelatedData, removePeerFromSource) shell out via
// the agent WebSocket path / re-encrypt keys and are deliberately NOT
// exercised here.
//
// All names are prefixed pcmCov / TestPcmCov to avoid collisions.

import (
	"context"
	"database/sql"
	"sort"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func pcmCovDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock, func()) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	return db, mock, func() { _ = db.Close() }
}

func pcmCovGateway(db *sql.DB) *Gateway {
	return &Gateway{
		connectionPool: &ConnectionPoolManager{currentDB: db},
		dbManager:      &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
	}
}

// ----------------------------------------------------------------------------
// mapKeys
// ----------------------------------------------------------------------------

func TestPcmCovMapKeys(t *testing.T) {
	m := map[string]interface{}{"a": 1, "b": 2, "c": 3}
	got := mapKeys(m)
	if len(got) != 3 {
		t.Fatalf("expected 3 keys, got %d (%v)", len(got), got)
	}
	sort.Strings(got)
	want := []string{"a", "b", "c"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("key %d = %q, want %q", i, got[i], want[i])
		}
	}

	if empty := mapKeys(map[string]interface{}{}); len(empty) != 0 {
		t.Fatalf("expected empty slice, got %v", empty)
	}
}

// ----------------------------------------------------------------------------
// parseInterfacePrefixes
// ----------------------------------------------------------------------------

func TestPcmCovParseInterfacePrefixes_DualStack(t *testing.T) {
	v4, v6 := parseInterfacePrefixes("10.101.113.254/24,fd53:53:55::1/64")
	if v4 != "10.101.113" {
		t.Fatalf("v4 prefix = %q, want 10.101.113", v4)
	}
	if v6 != "fd53:53:55" {
		t.Fatalf("v6 prefix = %q, want fd53:53:55", v6)
	}
}

func TestPcmCovParseInterfacePrefixes_V4Only(t *testing.T) {
	v4, v6 := parseInterfacePrefixes("192.168.1.1/24")
	if v4 != "192.168.1" {
		t.Fatalf("v4 prefix = %q, want 192.168.1", v4)
	}
	if v6 != "" {
		t.Fatalf("v6 prefix = %q, want empty", v6)
	}
}

func TestPcmCovParseInterfacePrefixes_Malformed(t *testing.T) {
	// Not 4 octets -> no v4 prefix; bare value with no prefix.
	v4, v6 := parseInterfacePrefixes("10.0.1/24,garbage")
	if v4 != "" {
		t.Fatalf("v4 prefix = %q, want empty for malformed input", v4)
	}
	if v6 != "" {
		t.Fatalf("v6 prefix = %q, want empty", v6)
	}
}

// ----------------------------------------------------------------------------
// remapPeerIPs
// ----------------------------------------------------------------------------

func TestPcmCovRemapPeerIPs_DualStackHappy(t *testing.T) {
	used4 := map[string]bool{}
	used6 := map[string]bool{}
	newAllowed, newWg, conflicts := remapPeerIPs(
		"10.1.1.50/32,fd00:1::50/128",
		"10.1.1.50/32",
		"10.2.2", "fd00:2",
		used4, used6,
	)
	if len(conflicts) != 0 {
		t.Fatalf("unexpected conflicts: %v", conflicts)
	}
	if newAllowed != "10.2.2.50/32,fd00:2::50/128" {
		t.Fatalf("newAllowedIPs = %q", newAllowed)
	}
	if newWg != "10.2.2.50/32" {
		t.Fatalf("newWgInterfaceIP = %q, want 10.2.2.50/32", newWg)
	}
}

func TestPcmCovRemapPeerIPs_Conflict(t *testing.T) {
	used4 := map[string]bool{"10.2.2.50": true}
	used6 := map[string]bool{}
	_, _, conflicts := remapPeerIPs("10.1.1.50/32", "", "10.2.2", "", used4, used6)
	if len(conflicts) != 1 {
		t.Fatalf("expected 1 conflict, got %v", conflicts)
	}
	if conflicts[0] != "10.2.2.50/32" {
		t.Fatalf("conflict = %q, want 10.2.2.50/32", conflicts[0])
	}
}

func TestPcmCovRemapPeerIPs_NoTargetKeepsAsIs(t *testing.T) {
	used4 := map[string]bool{}
	used6 := map[string]bool{}
	// No target v4/v6 prefixes -> entries kept verbatim, no conflicts.
	newAllowed, newWg, conflicts := remapPeerIPs(
		"10.9.9.9/32,fd09::9/128",
		"10.9.9.9/32",
		"", "",
		used4, used6,
	)
	if len(conflicts) != 0 {
		t.Fatalf("unexpected conflicts: %v", conflicts)
	}
	if newAllowed != "10.9.9.9/32,fd09::9/128" {
		t.Fatalf("newAllowedIPs = %q, want unchanged", newAllowed)
	}
	if newWg != "" {
		t.Fatalf("newWgInterfaceIP = %q, want empty (no target prefixes)", newWg)
	}
}

func TestPcmCovRemapPeerIPs_EmptyAndMalformedSegments(t *testing.T) {
	used4 := map[string]bool{}
	used6 := map[string]bool{}
	// Empty segments skipped; non-4-octet kept as-is.
	newAllowed, _, conflicts := remapPeerIPs(
		"  , 10.1.1.7/24 , 10.1.1/24",
		"",
		"10.5.5", "",
		used4, used6,
	)
	if len(conflicts) != 0 {
		t.Fatalf("unexpected conflicts: %v", conflicts)
	}
	if newAllowed != "10.5.5.7/24,10.1.1/24" {
		t.Fatalf("newAllowedIPs = %q", newAllowed)
	}
}

// ----------------------------------------------------------------------------
// loadSourcePeer (sqlmock)
// ----------------------------------------------------------------------------

func TestPcmCovLoadSourcePeer_Happy(t *testing.T) {
	db, mock, done := pcmCovDB(t)
	defer done()
	g := pcmCovGateway(db)

	cols := []string{
		"id", "peer_name", "public_key", "private_key_encrypted", "preshared_key_encrypted",
		"encryption_method", "endpoint", "allowed_ips", "persistent_keepalive",
		"peer_type", "user_id", "country_code", "wg_interface_ip", "peer_networks",
		"server_networks", "network_namespace", "overlay_autostart",
		"interface_id", "interface_name", "agent_id", "obfuscation_overrides",
		"routing_policy", "dns_only", "expires_at",
	}
	rows := sqlmock.NewRows(cols).AddRow(
		7, "alice", "PUBKEY", "encpriv", "encpsk",
		"aesgcm", "ep:51820", "10.1.1.50/32", 25,
		"client", "user-1", "AT", "10.1.1.50/32", "",
		"", "", false,
		3, "wg0", "agent-x", nil,
		"", false, nil,
	)
	mock.ExpectQuery("FROM wireguard_peers").WithArgs(7).WillReturnRows(rows)

	src, err := g.loadSourcePeer(context.Background(), db, 7)
	if err != nil {
		t.Fatalf("loadSourcePeer: %v", err)
	}
	if src.ID != 7 || src.PeerName != "alice" || src.PublicKey != "PUBKEY" {
		t.Fatalf("unexpected src: %+v", src)
	}
	if src.AllowedIPs != "10.1.1.50/32" || src.PersistentKeepalive != 25 {
		t.Fatalf("unexpected allowed/keepalive: %+v", src)
	}
	if src.InterfaceID != 3 || src.InterfaceName != "wg0" || src.AgentID != "agent-x" {
		t.Fatalf("unexpected interface/agent: %+v", src)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expectations: %v", err)
	}
}

func TestPcmCovLoadSourcePeer_NotFound(t *testing.T) {
	db, mock, done := pcmCovDB(t)
	defer done()
	g := pcmCovGateway(db)

	mock.ExpectQuery("FROM wireguard_peers").WithArgs(99).WillReturnError(sql.ErrNoRows)

	if _, err := g.loadSourcePeer(context.Background(), db, 99); err == nil {
		t.Fatal("expected error for missing peer")
	}
}

// ----------------------------------------------------------------------------
// collectUsedIPs (sqlmock)
// ----------------------------------------------------------------------------

func TestPcmCovCollectUsedIPs_Happy(t *testing.T) {
	db, mock, done := pcmCovDB(t)
	defer done()
	g := pcmCovGateway(db)

	rows := sqlmock.NewRows([]string{"allowed_ips"}).
		AddRow("10.1.1.5/32,fd00::5/128").
		AddRow("10.1.1.6/32").
		AddRow("")
	mock.ExpectQuery("FROM wireguard_peers").WithArgs(3).WillReturnRows(rows)

	used4, used6, err := g.collectUsedIPs(context.Background(), db, 3)
	if err != nil {
		t.Fatalf("collectUsedIPs: %v", err)
	}
	if !used4["10.1.1.5"] || !used4["10.1.1.6"] {
		t.Fatalf("missing v4 used IPs: %v", used4)
	}
	if !used6["fd00::5"] {
		t.Fatalf("missing v6 used IP: %v", used6)
	}
	if len(used4) != 2 || len(used6) != 1 {
		t.Fatalf("unexpected counts v4=%d v6=%d", len(used4), len(used6))
	}
}

func TestPcmCovCollectUsedIPs_QueryError(t *testing.T) {
	db, mock, done := pcmCovDB(t)
	defer done()
	g := pcmCovGateway(db)

	mock.ExpectQuery("FROM wireguard_peers").WithArgs(4).WillReturnError(sql.ErrConnDone)

	if _, _, err := g.collectUsedIPs(context.Background(), db, 4); err == nil {
		t.Fatal("expected error from query")
	}
}

// ----------------------------------------------------------------------------
// loadTargetInterface (sqlmock)
// ----------------------------------------------------------------------------

func TestPcmCovLoadTargetInterface_WireGuard(t *testing.T) {
	db, mock, done := pcmCovDB(t)
	defer done()
	g := pcmCovGateway(db)

	rows := sqlmock.NewRows([]string{"id", "interface_name", "agent_id", "address", "interface_role"}).
		AddRow(11, "wg0", "agent-z", "10.2.2.254/24", "server")
	mock.ExpectQuery("FROM wireguard_interfaces").WithArgs(11).WillReturnRows(rows)

	target, err := g.loadTargetInterface(context.Background(), db, 11)
	if err != nil {
		t.Fatalf("loadTargetInterface: %v", err)
	}
	if target.Protocol != "wireguard" {
		t.Fatalf("protocol = %q, want wireguard", target.Protocol)
	}
	if target.ID != 11 || target.InterfaceName != "wg0" || target.Address != "10.2.2.254/24" {
		t.Fatalf("unexpected target: %+v", target)
	}
}

func TestPcmCovLoadTargetInterface_NotFoundAnyProtocol(t *testing.T) {
	db, mock, done := pcmCovDB(t)
	defer done()
	g := pcmCovGateway(db)

	// All three protocol lookups fail -> error.
	mock.ExpectQuery("FROM wireguard_interfaces").WithArgs(404).WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery("FROM openvpn_interfaces").WithArgs(404).WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery("FROM ipsec_interfaces").WithArgs(404).WillReturnError(sql.ErrNoRows)

	if _, err := g.loadTargetInterface(context.Background(), db, 404); err == nil {
		t.Fatal("expected not-found error")
	}
}
