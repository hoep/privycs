package main

import (
	"context"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// ============================================================================
// overlay_cleanup_worker.go coverage tests
//
// Covers the constructor, the env-driven kill-switch predicate, the
// DB-derived expected-state loader (sqlmock, all three queries), the
// bypass-prune early-return / empty-set paths (sqlmock, no agent command
// sent), and the cleanupOrphans pure-diff "clean" path (no orphans => no
// agent command, returns early).
//
// No real DB, network, or exec. Gateway is built as a literal whose
// dbManager wraps a sqlmock *sql.DB. Unique prefix: ovclw
// ============================================================================

func ovclwGatewayWithMock(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	g := &Gateway{
		dbManager: &DatabaseManager{
			connectionPool: &ConnectionPoolManager{currentDB: db},
		},
	}
	return g, mock
}

func TestOvclwNewOverlayCleanupWorker(t *testing.T) {
	g := &Gateway{}
	w := NewOverlayCleanupWorker(g)
	if w == nil {
		t.Fatal("expected non-nil worker")
	}
	if w.gateway != g {
		t.Errorf("gateway not wired into worker")
	}
	if w.interval != overlayCleanupWorkerInterval {
		t.Errorf("interval = %v, want %v", w.interval, overlayCleanupWorkerInterval)
	}
	if w.grace != overlayCleanupGracePeriod {
		t.Errorf("grace = %v, want %v", w.grace, overlayCleanupGracePeriod)
	}
	if w.stopChan == nil || w.doneChan == nil {
		t.Errorf("channels must be initialized")
	}
}

func TestOvclwOverlayCleanupEnabled(t *testing.T) {
	cases := []struct {
		val  string
		want bool
	}{
		{"", true},     // default: enabled
		{"true", true}, // explicit enable
		{"1", true},    // any non-disable value
		{"yes", true},  // any non-disable value
		{"false", false},
		{"FALSE", false}, // case-insensitive
		{"0", false},
		{"no", false},
		{"off", false},
		{"  off  ", false}, // trimmed
	}
	for _, c := range cases {
		t.Setenv("PRIVYCS_OVERLAY_CLEANUP_WORKER_ENABLED", c.val)
		if got := overlayCleanupEnabled(); got != c.want {
			t.Errorf("overlayCleanupEnabled(%q) = %v, want %v", c.val, got, c.want)
		}
	}
}

func TestOvclwLoadExpectedState(t *testing.T) {
	g, mock := ovclwGatewayWithMock(t)
	w := NewOverlayCleanupWorker(g)

	// WireGuard live peers: ids 3 and 9 -> overlay_client_<id+100>.
	mock.ExpectQuery("FROM wireguard_peers").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(3).AddRow(9))
	// OpenVPN live clients: id 2 -> xproto_client_<id+5000>.
	mock.ExpectQuery("FROM openvpn_clients").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(2))
	// IPSec connections: id 11 -> xproto_client_<id+300>.
	mock.ExpectQuery("FROM ipsec_connections").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(11))

	state, err := w.loadExpectedState(context.Background(), "agent-x")
	if err != nil {
		t.Fatalf("loadExpectedState: %v", err)
	}
	if _, ok := state.wgLiveTableNames["overlay_client_103"]; !ok {
		t.Errorf("expected overlay_client_103 (peer 3+100) in wg set, got %v", state.wgLiveTableNames)
	}
	if _, ok := state.wgLiveTableNames["overlay_client_109"]; !ok {
		t.Errorf("expected overlay_client_109 (peer 9+100) in wg set")
	}
	if _, ok := state.ovpnLiveTableNames["xproto_client_5002"]; !ok {
		t.Errorf("expected xproto_client_5002 (client 2+5000) in ovpn set, got %v", state.ovpnLiveTableNames)
	}
	if _, ok := state.ipsecTableNames["xproto_client_311"]; !ok {
		t.Errorf("expected xproto_client_311 (conn 11+300) in ipsec set, got %v", state.ipsecTableNames)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet sqlmock expectations: %v", err)
	}
}

func TestOvclwLoadExpectedState_WGQueryError(t *testing.T) {
	g, mock := ovclwGatewayWithMock(t)
	w := NewOverlayCleanupWorker(g)

	mock.ExpectQuery("FROM wireguard_peers").
		WillReturnError(context.DeadlineExceeded)

	_, err := w.loadExpectedState(context.Background(), "agent-x")
	if err == nil {
		t.Fatal("expected error when wireguard_peers query fails")
	}
}

func TestOvclwPruneOrphanBypassRules_WGQueryErrorReturnsEarly(t *testing.T) {
	g, mock := ovclwGatewayWithMock(t)
	w := NewOverlayCleanupWorker(g)

	// First query errors => fail-safe skip; no further queries, no agent command.
	mock.ExpectQuery("FROM wireguard_peers").
		WillReturnError(context.DeadlineExceeded)

	// Must not panic / must return without contacting the (nil) agent.
	w.pruneOrphanBypassRules(context.Background(), "agent-x")

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet sqlmock expectations: %v", err)
	}
}

func TestOvclwPruneOrphanBypassRules_EmptyValidSetNoCommand(t *testing.T) {
	g, mock := ovclwGatewayWithMock(t)
	w := NewOverlayCleanupWorker(g)

	// All three queries return zero address-bearing rows => valid set is
	// empty => function returns before sending an agent command.
	mock.ExpectQuery("FROM wireguard_peers").
		WillReturnRows(sqlmock.NewRows([]string{"wg_interface_ip", "allowed_ips"}).AddRow("", ""))
	mock.ExpectQuery("FROM openvpn_clients").
		WillReturnRows(sqlmock.NewRows([]string{"a", "b", "c", "d", "e", "f"}).
			AddRow("", "", "", "", "", ""))
	mock.ExpectQuery("FROM ipsec_connections").
		WillReturnRows(sqlmock.NewRows([]string{"v4", "v6"}).AddRow("", ""))

	w.pruneOrphanBypassRules(context.Background(), "agent-x")

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet sqlmock expectations: %v", err)
	}
}

func TestOvclwCleanupOrphans_NilActualNoop(t *testing.T) {
	g, _ := ovclwGatewayWithMock(t)
	w := NewOverlayCleanupWorker(g)
	// nil inventory => immediate return, no agent contact.
	w.cleanupOrphans(context.Background(), "agent-x", nil, &expectedOverlayState{})
}

func TestOvclwCleanupOrphans_AllAccountedForNoCommand(t *testing.T) {
	g, _ := ovclwGatewayWithMock(t)
	w := NewOverlayCleanupWorker(g)

	expected := &expectedOverlayState{
		wgLiveTableNames:   map[string]struct{}{"overlay_client_103": {}},
		ovpnLiveTableNames: map[string]struct{}{"xproto_client_5002": {}},
		ipsecTableNames:    map[string]struct{}{"xproto_client_311": {}},
	}
	actual := &agentOverlayInventory{
		IPRules: []agentOverlayRuleEntry{
			{Family: "inet", Source: "10.0.0.1", Table: "overlay_client_103"}, // live -> skipped
			{Family: "inet", Source: "10.0.0.2", Table: "xproto_client_311"},  // ipsec -> skipped
		},
		Tables: []agentOverlayTableEntry{
			{Name: "overlay_client_103", Family: "inet"}, // live wg -> skipped
			{Name: "xproto_client_5002", Family: "inet"}, // live ovpn -> skipped
			{Name: "xproto_client_311", Family: "inet"},  // ipsec -> skipped
			{Name: "unrelated_table", Family: "inet"},    // not overlay/xproto prefix -> skipped
		},
	}
	// Every entry is either live or IPSec or unrelated => zero orphans =>
	// returns before calling SendCommandAndWait. If a bundle were produced
	// this would hang/error on the nil agent; reaching here proves the
	// clean path.
	w.cleanupOrphans(context.Background(), "agent-x", actual, expected)
}

func TestOvclwCleanupGraceConstants(t *testing.T) {
	// Guard the documented ADR-008 cadence/grace defaults.
	if overlayCleanupWorkerInterval != 5*time.Minute {
		t.Errorf("interval const = %v, want 5m", overlayCleanupWorkerInterval)
	}
	if overlayCleanupGracePeriod != 10*time.Minute {
		t.Errorf("grace const = %v, want 10m", overlayCleanupGracePeriod)
	}
}
