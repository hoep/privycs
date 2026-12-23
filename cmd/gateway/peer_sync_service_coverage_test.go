package main

// Coverage tests for peer_sync_service.go (WS5 monolith grind).
//
// Scope:
//   - splitIfaceAddr            (pure helper -- v4/v6 first-entry split)
//   - loadPeerBypassExcluded    (sqlmock reader -- bypass/excluded bucketing)
//   - executePeerSync           (early error/branch paths reachable via
//                                sqlmock WITHOUT the agent-deploy machinery:
//                                base-load error, target-load error,
//                                interface-load error, unsupported_protocol)
//
// The happy/synced path of executePeerSync routes through
// DeployWireguardToAgent (agent WebSocket push) and is deliberately NOT
// exercised here. All names are prefixed psyncCov / TestPsyncCov to avoid
// collisions with peer_clone_move_service_coverage_test.go (pcmCov).

import (
	"context"
	"database/sql"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func psyncCovDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock, func()) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	return db, mock, func() { _ = db.Close() }
}

func psyncCovGateway(db *sql.DB) *Gateway {
	return &Gateway{
		connectionPool: &ConnectionPoolManager{currentDB: db},
		dbManager:      &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
	}
}

// peerSourceData column list, mirrored from loadSourcePeer's Scan order.
// routing_policy / dns_only / expires_at were appended when the per-peer twin
// sync learned to reconcile them; the fixture must carry all 24 columns or the
// Scan fails and every executePeerSync path collapses into status "error".
var psyncCovPeerCols = []string{
	"id", "peer_name", "public_key", "private_key_encrypted", "preshared_key_encrypted",
	"encryption_method", "endpoint", "allowed_ips", "persistent_keepalive",
	"peer_type", "user_id", "country_code", "wg_interface_ip", "peer_networks",
	"server_networks", "network_namespace", "overlay_autostart",
	"interface_id", "interface_name", "agent_id", "obfuscation_overrides",
	"routing_policy", "dns_only", "expires_at",
}

func psyncCovPeerRow(id int, name, allowedIPs string, interfaceID int) *sqlmock.Rows {
	return sqlmock.NewRows(psyncCovPeerCols).AddRow(
		id, name, "PUBKEY", "encpriv", "encpsk",
		"aesgcm", "ep:51820", allowedIPs, 25,
		"client", nil, "AT", allowedIPs, "",
		"", "", false,
		interfaceID, "wg0", "agent-x", nil,
		"", false, nil,
	)
}

// ----------------------------------------------------------------------------
// splitIfaceAddr (pure)
// ----------------------------------------------------------------------------

func TestPsyncCovSplitIfaceAddr_DualStack(t *testing.T) {
	v4, v6 := splitIfaceAddr("10.101.113.254/24, fd53:53:55::1/64")
	if v4 != "10.101.113.254/24" {
		t.Fatalf("v4 = %q, want 10.101.113.254/24", v4)
	}
	if v6 != "fd53:53:55::1/64" {
		t.Fatalf("v6 = %q, want fd53:53:55::1/64", v6)
	}
}

func TestPsyncCovSplitIfaceAddr_V4Only(t *testing.T) {
	v4, v6 := splitIfaceAddr("192.168.1.1/24")
	if v4 != "192.168.1.1/24" {
		t.Fatalf("v4 = %q, want 192.168.1.1/24", v4)
	}
	if v6 != "" {
		t.Fatalf("v6 = %q, want empty", v6)
	}
}

func TestPsyncCovSplitIfaceAddr_FirstOfEachKept(t *testing.T) {
	// Multiple v4 and v6 entries: only the first of each kind is returned.
	v4, v6 := splitIfaceAddr("10.0.0.1/24,10.0.0.2/24,fd00::1/64,fd00::2/64")
	if v4 != "10.0.0.1/24" {
		t.Fatalf("v4 = %q, want first 10.0.0.1/24", v4)
	}
	if v6 != "fd00::1/64" {
		t.Fatalf("v6 = %q, want first fd00::1/64", v6)
	}
}

func TestPsyncCovSplitIfaceAddr_EmptyAndBlankParts(t *testing.T) {
	v4, v6 := splitIfaceAddr("")
	if v4 != "" || v6 != "" {
		t.Fatalf("empty input => v4=%q v6=%q, want both empty", v4, v6)
	}
	// Blank entries between commas are skipped.
	v4, v6 = splitIfaceAddr(" , ,10.5.5.5/32, ")
	if v4 != "10.5.5.5/32" {
		t.Fatalf("v4 = %q, want 10.5.5.5/32", v4)
	}
	if v6 != "" {
		t.Fatalf("v6 = %q, want empty", v6)
	}
}

// ----------------------------------------------------------------------------
// loadPeerBypassExcluded (sqlmock)
// ----------------------------------------------------------------------------

func TestPsyncCovLoadPeerBypassExcluded_Bucketing(t *testing.T) {
	db, mock, done := psyncCovDB(t)
	defer done()
	g := psyncCovGateway(db)

	rows := sqlmock.NewRows([]string{"network", "network_type"}).
		AddRow("10.10.10.0/24", "bypass").
		AddRow(" 10.20.20.0/24 ", "excluded").
		AddRow("", "bypass").               // blank -> skipped
		AddRow("10.30.30.0/24", "EXCLUDED") // case-insensitive
	mock.ExpectQuery("FROM peer_bypass_networks").WithArgs(42).WillReturnRows(rows)

	bypass, excluded, _ := g.loadPeerBypassExcluded(context.Background(), db, 42)

	if len(bypass) != 1 || bypass[0] != "10.10.10.0/24" {
		t.Fatalf("bypass = %v, want [10.10.10.0/24]", bypass)
	}
	if len(excluded) != 2 || excluded[0] != "10.20.20.0/24" || excluded[1] != "10.30.30.0/24" {
		t.Fatalf("excluded = %v, want trimmed [10.20.20.0/24 10.30.30.0/24]", excluded)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expectations: %v", err)
	}
}

func TestPsyncCovLoadPeerBypassExcluded_QueryError(t *testing.T) {
	db, mock, done := psyncCovDB(t)
	defer done()
	g := psyncCovGateway(db)

	mock.ExpectQuery("FROM peer_bypass_networks").WithArgs(7).WillReturnError(sql.ErrConnDone)

	bypass, excluded, _ := g.loadPeerBypassExcluded(context.Background(), db, 7)
	if bypass != nil || excluded != nil {
		t.Fatalf("on query error want nil,nil; got %v,%v", bypass, excluded)
	}
}

func TestPsyncCovLoadPeerBypassExcluded_DefaultTypeIsBypass(t *testing.T) {
	db, mock, done := psyncCovDB(t)
	defer done()
	g := psyncCovGateway(db)

	// COALESCE(network_type,'bypass') yields "bypass" for an unknown type too.
	rows := sqlmock.NewRows([]string{"network", "network_type"}).
		AddRow("10.40.40.0/24", "something-else")
	mock.ExpectQuery("FROM peer_bypass_networks").WithArgs(9).WillReturnRows(rows)

	bypass, excluded, _ := g.loadPeerBypassExcluded(context.Background(), db, 9)
	if len(bypass) != 1 || bypass[0] != "10.40.40.0/24" {
		t.Fatalf("non-excluded type should bucket as bypass; got bypass=%v", bypass)
	}
	if len(excluded) != 0 {
		t.Fatalf("excluded should be empty; got %v", excluded)
	}
}

// ----------------------------------------------------------------------------
// executePeerSync -- early error/branch paths (no agent deploy reached)
// ----------------------------------------------------------------------------

func TestPsyncCovExecutePeerSync_BaseLoadError(t *testing.T) {
	db, mock, done := psyncCovDB(t)
	defer done()
	g := psyncCovGateway(db)

	// loadSourcePeer(base) fails on the very first query.
	mock.ExpectQuery("FROM wireguard_peers").WithArgs(101).WillReturnError(sql.ErrNoRows)

	resp := g.executePeerSync(context.Background(), PeerSyncRequest{BasePeerID: 101, TargetPeerID: 202})
	if resp.Status != "error" {
		t.Fatalf("status = %q, want error", resp.Status)
	}
	if resp.Applied {
		t.Fatalf("Applied should be false on base-load error")
	}
}

func TestPsyncCovExecutePeerSync_TargetLoadError(t *testing.T) {
	db, mock, done := psyncCovDB(t)
	defer done()
	g := psyncCovGateway(db)

	// base loads OK, target load fails.
	mock.ExpectQuery("FROM wireguard_peers").WithArgs(101).
		WillReturnRows(psyncCovPeerRow(101, "base", "10.1.1.5/32", 3))
	mock.ExpectQuery("FROM wireguard_peers").WithArgs(202).WillReturnError(sql.ErrConnDone)

	resp := g.executePeerSync(context.Background(), PeerSyncRequest{BasePeerID: 101, TargetPeerID: 202})
	if resp.Status != "error" {
		t.Fatalf("status = %q, want error", resp.Status)
	}
}

func TestPsyncCovExecutePeerSync_InterfaceLoadError(t *testing.T) {
	db, mock, done := psyncCovDB(t)
	defer done()
	g := psyncCovGateway(db)

	// base + target load OK (target interface_id = 11), then loadTargetInterface
	// fails for all three protocol tables -> "load target interface" error.
	mock.ExpectQuery("FROM wireguard_peers").WithArgs(101).
		WillReturnRows(psyncCovPeerRow(101, "base", "10.1.1.5/32", 3))
	mock.ExpectQuery("FROM wireguard_peers").WithArgs(202).
		WillReturnRows(psyncCovPeerRow(202, "target", "10.2.2.5/32", 11))
	mock.ExpectQuery("FROM wireguard_interfaces").WithArgs(11).WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery("FROM openvpn_interfaces").WithArgs(11).WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery("FROM ipsec_interfaces").WithArgs(11).WillReturnError(sql.ErrNoRows)

	resp := g.executePeerSync(context.Background(), PeerSyncRequest{BasePeerID: 101, TargetPeerID: 202})
	if resp.Status != "error" {
		t.Fatalf("status = %q, want error", resp.Status)
	}
}

func TestPsyncCovExecutePeerSync_UnsupportedProtocol(t *testing.T) {
	db, mock, done := psyncCovDB(t)
	defer done()
	g := psyncCovGateway(db)

	// base + target load OK, then loadTargetInterface resolves to an OpenVPN
	// interface (wireguard lookup misses, openvpn hits) -> non-wireguard
	// protocol short-circuits to "unsupported_protocol" before any deploy.
	mock.ExpectQuery("FROM wireguard_peers").WithArgs(101).
		WillReturnRows(psyncCovPeerRow(101, "base", "10.1.1.5/32", 3))
	mock.ExpectQuery("FROM wireguard_peers").WithArgs(202).
		WillReturnRows(psyncCovPeerRow(202, "target", "10.2.2.5/32", 11))
	mock.ExpectQuery("FROM wireguard_interfaces").WithArgs(11).WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery("FROM openvpn_interfaces").WithArgs(11).
		WillReturnRows(sqlmock.NewRows([]string{"id", "interface_name", "agent_id", "address", "interface_role"}).
			AddRow(11, "tun0", "agent-z", "10.8.0.1/24", "server"))

	resp := g.executePeerSync(context.Background(), PeerSyncRequest{BasePeerID: 101, TargetPeerID: 202})
	if resp.Status != "unsupported_protocol" {
		t.Fatalf("status = %q, want unsupported_protocol", resp.Status)
	}
	if resp.Error == "" {
		t.Fatalf("expected a non-empty Error message for unsupported_protocol")
	}
}
