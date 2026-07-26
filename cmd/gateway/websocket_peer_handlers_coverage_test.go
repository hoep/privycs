package main

import (
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// wphCovGateway builds a Gateway with a sqlmock-backed dbManager and the
// peer-state bookkeeping fields initialized.
func wphCovGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	g := &Gateway{
		dbManager:               &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
		agents:                  map[string]*AgentConnection{},
		pendingPeerStateChanges: make(map[string]*PendingPeerStateChange),
		lastBroadcastTimes:      make(map[string]time.Time),
		startupTime:             time.Now(),
		startupGracePeriod:      60 * time.Second,
	}
	return g, mock
}

const wphCovKey = "abcdef0123456789" // >= 8 chars so [:8] slices are safe

func TestWphCovStorePeerActivityEventNilDB(t *testing.T) {
	g := &Gateway{dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: nil}}}
	err := g.storePeerActivityEvent("connected", wphCovKey, "1.2.3.4:51820", "10.0.0.2/32", "wg0", "agent-1", "", nil)
	if err == nil {
		t.Fatal("expected error when database manager unavailable")
	}
}

func TestWphCovStorePeerActivityEventStartupGrace(t *testing.T) {
	g, _ := wphCovGateway(t)
	// Still inside the 60s startup grace window -> debounce suppresses, no DB I/O.
	err := g.storePeerActivityEvent("connected", wphCovKey, "1.2.3.4:51820", "10.0.0.2/32", "wg0", "agent-1", "", nil)
	if err != nil {
		t.Fatalf("storePeerActivityEvent during grace must return nil, got %v", err)
	}
}

func TestWphCovIsInStartupGracePeriod(t *testing.T) {
	g, _ := wphCovGateway(t)
	if !g.isInStartupGracePeriod() {
		t.Fatal("expected to be inside grace period right after startup")
	}
	// Push startupTime into the past so the window has elapsed.
	g.startupTime = time.Now().Add(-2 * time.Minute)
	if g.isInStartupGracePeriod() {
		t.Fatal("expected grace period to be over")
	}
}

func TestWphCovCheckPeerEventDuplicate(t *testing.T) {
	g, mock := wphCovGateway(t)
	// connected is never suppressed (no DB access).
	if g.checkPeerEventDuplicate("connected", wphCovKey, "wg0") {
		t.Fatal("connected events must never be flagged duplicate")
	}
	// disconnected for a peer we do NOT track as connected -> suppressed
	// (peer_connection_state returns no row).
	mock.ExpectQuery("FROM peer_connection_state").
		WithArgs(wphCovKey, "wg0").
		WillReturnError(errors.New("no rows"))
	if !g.checkPeerEventDuplicate("disconnected", wphCovKey, "wg0") {
		t.Fatal("disconnected for an untracked peer must be suppressed")
	}

	// REGRESSION GUARD: a real disconnect for a peer we DO track as connected must
	// NOT be suppressed. This is the exact wedge that stalled the Live Activity feed:
	// the disconnect used to be dropped as a "duplicate" (no stored connect in 24h),
	// leaving peer_connection_state stuck at connected so every later connect no-op'd.
	mock.ExpectQuery("FROM peer_connection_state").
		WithArgs(wphCovKey, "wg0").
		WillReturnRows(sqlmock.NewRows([]string{"is_connected"}).AddRow(true))
	if g.checkPeerEventDuplicate("disconnected", wphCovKey, "wg0") {
		t.Fatal("disconnect for a peer tracked as connected must be persisted, not suppressed")
	}
}

func TestWphCovPeerConnectedRecently(t *testing.T) {
	g, mock := wphCovGateway(t)
	// Tracked state is_connected=true -> considered connected.
	rows := sqlmock.NewRows([]string{"is_connected"}).AddRow(true)
	mock.ExpectQuery("FROM peer_connection_state").WithArgs(wphCovKey, "wg0").WillReturnRows(rows)
	if !g.peerConnectedRecently(wphCovKey, "wg0") {
		t.Fatal("expected true when tracked state is connected")
	}

	// Tracked state is_connected=false -> NOT connected (must persist a real disconnect
	// only for peers we believe were connected).
	rowsFalse := sqlmock.NewRows([]string{"is_connected"}).AddRow(false)
	mock.ExpectQuery("FROM peer_connection_state").WithArgs(wphCovKey, "wg0").WillReturnRows(rowsFalse)
	if g.peerConnectedRecently(wphCovKey, "wg0") {
		t.Fatal("expected false when tracked state is disconnected")
	}

	// Error/no row -> not connected.
	mock.ExpectQuery("FROM peer_connection_state").WithArgs(wphCovKey, "wg0").WillReturnError(errors.New("no rows"))
	if g.peerConnectedRecently(wphCovKey, "wg0") {
		t.Fatal("expected false when lookup errors")
	}
}

func TestWphCovShouldBroadcastPeerEvent(t *testing.T) {
	g, _ := wphCovGateway(t)
	// First call for a fresh key -> allowed.
	if !g.shouldBroadcastPeerEvent("connected", wphCovKey, "wg0") {
		t.Fatal("first broadcast must be allowed")
	}
	// Immediate repeat within 2s -> suppressed.
	if g.shouldBroadcastPeerEvent("connected", wphCovKey, "wg0") {
		t.Fatal("duplicate broadcast within 2s must be suppressed")
	}
}

func TestWphCovGetPeerIDFromDatabaseFound(t *testing.T) {
	g, mock := wphCovGateway(t)
	rows := sqlmock.NewRows([]string{"id"}).AddRow("peer-42")
	mock.ExpectQuery("FROM wireguard_peers").WithArgs(wphCovKey, "wg0", "agent-1").WillReturnRows(rows)
	if got := g.getPeerIDFromDatabase(wphCovKey, "wg0", "agent-1"); got != "peer-42" {
		t.Fatalf("expected peer-42, got %q", got)
	}
}

func TestWphCovGetPeerIDFromDatabaseFallback(t *testing.T) {
	g, mock := wphCovGateway(t)
	mock.ExpectQuery("FROM wireguard_peers").WithArgs(wphCovKey, "wg0", "agent-1").WillReturnError(errors.New("no rows"))
	got := g.getPeerIDFromDatabase(wphCovKey, "wg0", "agent-1")
	if got != "unknown_"+wphCovKey[:8] {
		t.Fatalf("expected unknown fallback, got %q", got)
	}
}

func TestWphCovInsertPeerActivityEventHappy(t *testing.T) {
	g, mock := wphCovGateway(t)
	mock.ExpectExec("INSERT INTO peer_activity_events").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("INSERT INTO peer_connection_state").WillReturnResult(sqlmock.NewResult(1, 1))
	err := g.insertPeerActivityEvent("evt-1", "peer-1", wphCovKey, "1.2.3.4:51820", "10.0.0.2/32",
		"agent-1", "wg0", "connected", nil, "")
	if err != nil {
		t.Fatalf("insertPeerActivityEvent: %v", err)
	}
}

func TestWphCovInsertPeerActivityEventInsertError(t *testing.T) {
	g, mock := wphCovGateway(t)
	mock.ExpectExec("INSERT INTO peer_activity_events").WillReturnError(errors.New("insert boom"))
	err := g.insertPeerActivityEvent("evt-1", "peer-1", wphCovKey, "1.2.3.4:51820", "10.0.0.2/32",
		"agent-1", "wg0", "connected", nil, "")
	if err == nil {
		t.Fatal("expected insert error to propagate")
	}
}

func TestWphCovInsertPeerActivityEventUpsertErrorTolerated(t *testing.T) {
	g, mock := wphCovGateway(t)
	mock.ExpectExec("INSERT INTO peer_activity_events").WillReturnResult(sqlmock.NewResult(1, 1))
	// Upsert failure is logged but must NOT fail the operation.
	mock.ExpectExec("INSERT INTO peer_connection_state").WillReturnError(errors.New("upsert boom"))
	err := g.insertPeerActivityEvent("evt-1", "peer-1", wphCovKey, "1.2.3.4:51820", "10.0.0.2/32",
		"agent-1", "wg0", "connected", nil, "")
	if err != nil {
		t.Fatalf("upsert failure must be tolerated, got %v", err)
	}
}

func TestWphCovBroadcastPeerActivityEventWithMeta(t *testing.T) {
	g, mock := wphCovGateway(t)
	rows := sqlmock.NewRows([]string{"peer_name", "peer_type", "interface_role"}).
		AddRow("laptop", "computer", "standard")
	mock.ExpectQuery("FROM wireguard_peers").WithArgs(wphCovKey).WillReturnRows(rows)
	// No browser clients registered -> broadcast is a safe no-op.
	g.broadcastPeerActivityEvent("connected", wphCovKey, "1.2.3.4:51820", "wg0", "agent-1")
}

func TestWphCovBroadcastPeerActivityEventNoMeta(t *testing.T) {
	g, mock := wphCovGateway(t)
	mock.ExpectQuery("FROM wireguard_peers").WithArgs(wphCovKey).WillReturnError(errors.New("no rows"))
	// Metadata lookup fails -> defaults used, still broadcasts without panic.
	g.broadcastPeerActivityEvent("disconnected", wphCovKey, "1.2.3.4:51820", "wg0", "agent-1")
}

func TestWphCovStoreWireGuardPeerEventHappy(t *testing.T) {
	g, mock := wphCovGateway(t)
	fkRows := sqlmock.NewRows([]string{"id", "interface_id", "peer_name"}).AddRow(7, 3, "laptop")
	mock.ExpectQuery("FROM wireguard_peers").WithArgs(wphCovKey, "wg0", "agent-1").WillReturnRows(fkRows)
	mock.ExpectExec("INSERT INTO wireguard_peer_events").WillReturnResult(sqlmock.NewResult(1, 1))
	g.storeWireGuardPeerEvent("connected", wphCovKey, "1.2.3.4:51820", "10.0.0.2/32", "wg0", "agent-1", "")
}

func TestWphCovStoreWireGuardPeerEventNoFK(t *testing.T) {
	g, mock := wphCovGateway(t)
	// FK lookup fails -> event stored without FK references (insert still runs).
	mock.ExpectQuery("FROM wireguard_peers").WithArgs(wphCovKey, "wg0", "agent-1").WillReturnError(errors.New("no rows"))
	mock.ExpectExec("INSERT INTO wireguard_peer_events").WillReturnResult(sqlmock.NewResult(1, 1))
	g.storeWireGuardPeerEvent("disconnected", wphCovKey, "1.2.3.4:51820", "10.0.0.2/32", "wg0", "agent-1", "idle")
}

func TestWphCovHandlePeerStateChangeStartupGrace(t *testing.T) {
	g, _ := wphCovGateway(t)
	// Inside grace period -> suppressed immediately, no DB access.
	g.handlePeerStateChangeWithDebounce(wphCovKey, "1.2.3.4:51820", "10.0.0.2/32", "wg0", "agent-1", "", nil, true)
}

func TestWphCovHandlePeerStateChangeNoStateChange(t *testing.T) {
	g, mock := wphCovGateway(t)
	// Past the grace period.
	g.startupTime = time.Now().Add(-2 * time.Minute)
	// DB already reports connected == newState -> no pending change scheduled.
	rows := sqlmock.NewRows([]string{"is_connected"}).AddRow(true)
	mock.ExpectQuery("FROM peer_connection_state").WithArgs(wphCovKey, "wg0").WillReturnRows(rows)

	g.handlePeerStateChangeWithDebounce(wphCovKey, "1.2.3.4:51820", "10.0.0.2/32", "wg0", "agent-1", "", nil, true)

	if len(g.pendingPeerStateChanges) != 0 {
		t.Fatalf("no pending change expected when state unchanged, got %d", len(g.pendingPeerStateChanges))
	}
}

func TestWphCovBroadcastStabilizedNoPending(t *testing.T) {
	g, _ := wphCovGateway(t)
	// Unknown key -> immediate return, no DB access, no panic.
	g.broadcastStabilizedPeerStateChange("missing-key")
}
