package main

// Unit coverage for overlay_namespace_manager.go pure / sqlmock-able functions.
//
// Covered here:
//   - resolveEndpointToIP                (pure: no-port + already-IP branches, no network)
//   - generateWireGuardConfigContent     (pure string builder, multiple field branches)
//   - getAgentIDForInterface             (sqlmock SELECT agent_id; empty + error + ok)
//   - getRoutingInterfaces               (sqlmock rows; multi-row + query error)
//   - ListActiveNamespacesFromDB         (sqlmock rows + query error)
//   - CleanupOrphanedNamespaces          (sqlmock UPDATE exec + error)
//   - DeactivatePeerNamespace            (sqlmock GetPeerName empty/error early-return)
//   - SyncOverlayPeerStatus              (sqlmock no-peers short-circuit + query error)
//
// Functions that shell out / require a live agent (CreateNamespaceViaAgent,
// StartWireGuardViaAgent, ActivatePeerNamespace, GetNamespaceStatusViaAgent, ...)
// are intentionally NOT exercised here.

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func ovnmNewMock(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	return db, mock
}

func ovnmManager(db *sql.DB) *OverlayNamespaceManager {
	return &OverlayNamespaceManager{getDB: func() *sql.DB { return db }}
}

func TestOvnmResolveEndpointToIP(t *testing.T) {
	// No colon -> returned verbatim.
	if got := resolveEndpointToIP("example.com"); got != "example.com" {
		t.Errorf("no-port: got %q want %q", got, "example.com")
	}
	// Already an IPv4 address with port -> returned verbatim.
	if got := resolveEndpointToIP("203.0.113.5:51820"); got != "203.0.113.5:51820" {
		t.Errorf("ipv4: got %q want %q", got, "203.0.113.5:51820")
	}
	// Already an IPv6 literal host (LastIndex on ':' splits the port) -> the host
	// portion before the final colon is a valid IP, returned verbatim.
	in := "2001:db8::1:51820"
	if got := resolveEndpointToIP(in); got != in {
		t.Errorf("ipv6: got %q want %q", got, in)
	}
}

func TestOvnmGenerateWireGuardConfigContentFull(t *testing.T) {
	m := &OverlayNamespaceManager{}
	cfg := m.generateWireGuardConfigContent(
		"exit-de",
		sql.NullString{String: "PRIVKEY==", Valid: true},
		sql.NullString{String: "10.8.0.2/32,fd00::2/128", Valid: true},
		sql.NullString{String: "0.0.0.0/0,::/0", Valid: true},
		sql.NullString{String: "1.1.1.1", Valid: true}, // dns deliberately ignored
		sql.NullInt64{Int64: 1380, Valid: true},
		sql.NullString{String: "PEERPUB==", Valid: true},
		sql.NullString{String: "vpn.example.com:51820", Valid: true},
		sql.NullString{String: "PSK==", Valid: true},
		sql.NullInt64{Int64: 25, Valid: true},
	)

	wantContains := []string{
		"[Interface]",
		"# VPN Provider Peer: exit-de",
		"PrivateKey = PRIVKEY==",
		"Address = 10.8.0.2/32, fd00::2/128", // comma expanded to ", "
		"MTU = 1380",
		"Table = off",
		"PostUp = ip route replace default dev exit-de",
		"[Peer]",
		"PublicKey = PEERPUB==",
		"# DNS-Endpoint: vpn.example.com:51820",
		"Endpoint = vpn.example.com:51820",
		"AllowedIPs = 0.0.0.0/0, ::/0",
		"PresharedKey = PSK==",
		"PersistentKeepalive = 25",
	}
	for _, w := range wantContains {
		if !strings.Contains(cfg, w) {
			t.Errorf("config missing %q\n---\n%s", w, cfg)
		}
	}
	// DNS must be skipped per source comment (catch-22 avoidance).
	if strings.Contains(cfg, "DNS = 1.1.1.1") {
		t.Errorf("DNS line must be omitted, got:\n%s", cfg)
	}
}

func TestOvnmGenerateWireGuardConfigContentDefaults(t *testing.T) {
	m := &OverlayNamespaceManager{}
	// All optional fields invalid/zero -> fallback AllowedIPs, no keepalive/MTU/PSK.
	cfg := m.generateWireGuardConfigContent(
		"exit-min",
		sql.NullString{}, sql.NullString{}, sql.NullString{}, sql.NullString{},
		sql.NullInt64{},
		sql.NullString{}, sql.NullString{}, sql.NullString{},
		sql.NullInt64{},
	)
	if !strings.Contains(cfg, "AllowedIPs = 0.0.0.0/0, ::/0") {
		t.Errorf("expected fallback AllowedIPs, got:\n%s", cfg)
	}
	for _, absent := range []string{"PrivateKey =", "MTU =", "PresharedKey =", "PersistentKeepalive =", "Endpoint ="} {
		if strings.Contains(cfg, absent) {
			t.Errorf("did not expect %q in minimal config:\n%s", absent, cfg)
		}
	}
}

func TestOvnmGetAgentIDForInterface(t *testing.T) {
	ctx := context.Background()

	// Happy path.
	db, mock := ovnmNewMock(t)
	defer db.Close()
	mock.ExpectQuery("SELECT agent_id FROM wireguard_interfaces").
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id"}).AddRow("agent-xyz"))
	got, err := ovnmManager(db).getAgentIDForInterface(ctx, 7)
	if err != nil || got != "agent-xyz" {
		t.Fatalf("happy: got=%q err=%v", got, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("happy expectations: %v", err)
	}

	// Empty agent_id -> error.
	db2, mock2 := ovnmNewMock(t)
	defer db2.Close()
	mock2.ExpectQuery("SELECT agent_id FROM wireguard_interfaces").
		WithArgs(8).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id"}).AddRow(""))
	if _, err := ovnmManager(db2).getAgentIDForInterface(ctx, 8); err == nil {
		t.Error("empty agent_id: expected error")
	}

	// Query error.
	db3, mock3 := ovnmNewMock(t)
	defer db3.Close()
	mock3.ExpectQuery("SELECT agent_id FROM wireguard_interfaces").
		WithArgs(9).
		WillReturnError(errors.New("boom"))
	if _, err := ovnmManager(db3).getAgentIDForInterface(ctx, 9); err == nil {
		t.Error("query error: expected error")
	}
}

func TestOvnmGetRoutingInterfaces(t *testing.T) {
	ctx := context.Background()

	db, mock := ovnmNewMock(t)
	defer db.Close()
	mock.ExpectQuery("FROM peer_routing_rules").
		WithArgs(42).
		WillReturnRows(sqlmock.NewRows([]string{"interface_name"}).
			AddRow("wg0").AddRow("wg1"))
	got, err := ovnmManager(db).getRoutingInterfaces(ctx, 42)
	if err != nil {
		t.Fatalf("getRoutingInterfaces err: %v", err)
	}
	if len(got) != 2 || got[0] != "wg0" || got[1] != "wg1" {
		t.Errorf("got %v want [wg0 wg1]", got)
	}

	// Query error.
	db2, mock2 := ovnmNewMock(t)
	defer db2.Close()
	mock2.ExpectQuery("FROM peer_routing_rules").
		WithArgs(43).
		WillReturnError(errors.New("nope"))
	if _, err := ovnmManager(db2).getRoutingInterfaces(ctx, 43); err == nil {
		t.Error("expected query error")
	}
}

func TestOvnmListActiveNamespacesFromDB(t *testing.T) {
	ctx := context.Background()

	db, mock := ovnmNewMock(t)
	defer db.Close()
	mock.ExpectQuery("FROM wireguard_peers").
		WillReturnRows(sqlmock.NewRows([]string{"network_namespace"}).
			AddRow("ns-a").AddRow("ns-b"))
	got, err := ovnmManager(db).ListActiveNamespacesFromDB(ctx)
	if err != nil {
		t.Fatalf("list err: %v", err)
	}
	if len(got) != 2 || got[0] != "ns-a" {
		t.Errorf("got %v", got)
	}

	db2, mock2 := ovnmNewMock(t)
	defer db2.Close()
	mock2.ExpectQuery("FROM wireguard_peers").WillReturnError(errors.New("fail"))
	if _, err := ovnmManager(db2).ListActiveNamespacesFromDB(ctx); err == nil {
		t.Error("expected query error")
	}
}

func TestOvnmCleanupOrphanedNamespaces(t *testing.T) {
	ctx := context.Background()

	db, mock := ovnmNewMock(t)
	defer db.Close()
	mock.ExpectExec("UPDATE wireguard_peers").
		WillReturnResult(sqlmock.NewResult(0, 3))
	if err := ovnmManager(db).CleanupOrphanedNamespaces(ctx); err != nil {
		t.Fatalf("cleanup err: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("exec expectations: %v", err)
	}

	db2, mock2 := ovnmNewMock(t)
	defer db2.Close()
	mock2.ExpectExec("UPDATE wireguard_peers").WillReturnError(errors.New("denied"))
	if err := ovnmManager(db2).CleanupOrphanedNamespaces(ctx); err == nil {
		t.Error("expected exec error")
	}
}

func TestOvnmDeactivatePeerNamespaceEarlyReturns(t *testing.T) {
	ctx := context.Background()

	// GetPeerName returns empty -> error before any agent command.
	db, mock := ovnmNewMock(t)
	defer db.Close()
	mock.ExpectQuery("SELECT peer_name FROM wireguard_peers").
		WithArgs(11).
		WillReturnRows(sqlmock.NewRows([]string{"peer_name"}).AddRow(""))
	if err := ovnmManager(db).DeactivatePeerNamespace(ctx, 11, 1); err == nil {
		t.Error("empty peer_name: expected error")
	}

	// GetPeerName query error -> error.
	db2, mock2 := ovnmNewMock(t)
	defer db2.Close()
	mock2.ExpectQuery("SELECT peer_name FROM wireguard_peers").
		WithArgs(12).
		WillReturnError(errors.New("missing"))
	if err := ovnmManager(db2).DeactivatePeerNamespace(ctx, 12, 1); err == nil {
		t.Error("query error: expected error")
	}
}

func TestOvnmSyncOverlayPeerStatus(t *testing.T) {
	ctx := context.Background()

	// No peers -> short-circuit nil before any agent interaction (gateway untouched).
	db, mock := ovnmNewMock(t)
	defer db.Close()
	mock.ExpectQuery("FROM wireguard_peers").
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "peer_name", "network_namespace"}))
	if err := ovnmManager(db).SyncOverlayPeerStatus(ctx, "agent-1"); err != nil {
		t.Fatalf("no-peers sync err: %v", err)
	}

	// Query error -> propagated.
	db2, mock2 := ovnmNewMock(t)
	defer db2.Close()
	mock2.ExpectQuery("FROM wireguard_peers").
		WithArgs("agent-2").
		WillReturnError(errors.New("db down"))
	if err := ovnmManager(db2).SyncOverlayPeerStatus(ctx, "agent-2"); err == nil {
		t.Error("expected query error")
	}
}
