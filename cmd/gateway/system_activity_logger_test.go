package main

// Tests for system_activity_logger.go. All 22 Log* funcs were 0%%
// (LogSystemEvent was already at 65%%; this commit covers the 18 wrapper
// funcs that delegate to it via specific event_type/category/severity
// shapes, plus 3 sub-cases for LogSystemEvent itself to lift it to 100%%).
//
// Each wrapper test queues a single INSERT INTO system_activity_events
// expectation; LogSystemEvent does the marshal + INSERT + broadcast.
// browserClients map is left nil so the broadcast is a no-op.

import (
	"context"
	"net"
	"sync"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// newGatewayForActivityTest assembles the minimal Gateway state needed by
// the activity logger: dbManager.connectionPool.currentDB pointing at
// sqlmock, plus an initialised browserClients map so the broadcast is a
// no-op (zero clients).
func newGatewayForActivityTest(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	pool := &ConnectionPoolManager{currentDB: db}
	dbMgr := &DatabaseManager{connectionPool: pool}
	g := &Gateway{
		dbManager:           dbMgr,
		browserClients:      map[*BrowserClient]bool{},
		browserClientsMutex: sync.RWMutex{},
	}
	return g, mock
}

// expectActivityInsert queues the single INSERT INTO system_activity_events
// expectation that every Log* call eventually fires.
func expectActivityInsert(mock sqlmock.Sqlmock) {
	mock.ExpectExec(`INSERT INTO system_activity_events`).
		WillReturnResult(sqlmock.NewResult(0, 1))
}

// ============================================================================
// Service lifecycle events
// ============================================================================

func TestGateway_LogGatewayStarted(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	expectActivityInsert(mock)
	g.LogGatewayStarted()
}

func TestGateway_LogGatewayStopped(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	expectActivityInsert(mock)
	g.LogGatewayStopped()
}

func TestGateway_LogAgentConnected(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	expectActivityInsert(mock)
	g.LogAgentConnected("agent-1", "edge-east")
}

func TestGateway_LogAgentDisconnected(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	expectActivityInsert(mock)
	g.LogAgentDisconnected("agent-1", "edge-east", "connection lost")
}

// ============================================================================
// Authentication events
// ============================================================================

func TestGateway_LogUserLogin_Success(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	expectActivityInsert(mock)
	g.LogUserLogin("user-1", "alice", net.ParseIP("1.2.3.4"), "sess-1", true)
}

func TestGateway_LogUserLogin_Failure(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	expectActivityInsert(mock)
	// Failure path uses 'user_login_failed' event_type + 'warning' severity.
	g.LogUserLogin("user-1", "alice", net.ParseIP("1.2.3.4"), "sess-1", false)
}

func TestGateway_LogUserLogout(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	expectActivityInsert(mock)
	g.LogUserLogout("user-1", "alice", "sess-1")
}

// ============================================================================
// User management events
// ============================================================================

func TestGateway_LogUserCreated(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	expectActivityInsert(mock)
	g.LogUserCreated("actor-1", "admin", "user-2", "bob", "user")
}

func TestGateway_LogUserDeleted(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	expectActivityInsert(mock)
	g.LogUserDeleted("actor-1", "admin", "user-2", "bob")
}

func TestGateway_LogUserRoleChanged(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	expectActivityInsert(mock)
	g.LogUserRoleChanged("actor-1", "admin", "user-2", "bob", "user", "admin")
}

func TestGateway_LogUserDisabled(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	expectActivityInsert(mock)
	g.LogUserDisabled("actor-1", "admin", "user-2", "bob")
}

func TestGateway_LogUserEnabled(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	expectActivityInsert(mock)
	g.LogUserEnabled("actor-1", "admin", "user-2", "bob")
}

// ============================================================================
// Interface management events
// ============================================================================

func TestGateway_LogInterfaceCreated(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	expectActivityInsert(mock)
	g.LogInterfaceCreated("actor-1", "admin", "iface-1", "wg0", "wireguard", "agent-1",
		map[string]interface{}{"port": 51820})
}

func TestGateway_LogInterfaceDeleted(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	expectActivityInsert(mock)
	g.LogInterfaceDeleted("actor-1", "admin", "iface-1", "wg0", "agent-1")
}

func TestGateway_LogInterfaceUpdated(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	expectActivityInsert(mock)
	g.LogInterfaceUpdated("actor-1", "admin", "iface-1", "wg0",
		map[string]interface{}{"port": 51821})
}

func TestGateway_LogInterfaceControlAction(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	expectActivityInsert(mock)
	g.LogInterfaceControlAction("actor-1", "admin", "iface-1", "wg0", "start", "agent-1", true)
}

// ============================================================================
// Peer management events
// ============================================================================

func TestGateway_LogPeerCreated(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	expectActivityInsert(mock)
	g.LogPeerCreated("actor-1", "admin", "peer-1", "alice-laptop", "wg0",
		map[string]interface{}{"public_key": "<pubkey>"})
}

func TestGateway_LogPeerDeleted(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	expectActivityInsert(mock)
	g.LogPeerDeleted("actor-1", "admin", "peer-1", "alice-laptop", "wg0")
}

func TestGateway_LogPeerUpdated(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	expectActivityInsert(mock)
	g.LogPeerUpdated("actor-1", "admin", "peer-1", "alice-laptop", "wg0",
		map[string]interface{}{"allowed_ips": "10.0.0.5/32"})
}

func TestGateway_LogPeerConfigDownloaded(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	expectActivityInsert(mock)
	g.LogPeerConfigDownloaded("actor-1", "admin", "peer-1", "alice-laptop", "qr")
}

func TestGateway_LogOpenvpnExitDeleted(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	expectActivityInsert(mock)
	g.LogOpenvpnExitDeleted("actor-1", "admin", 42, "us-east-1", "nordvpn")
}

// ============================================================================
// Security events
// ============================================================================

func TestGateway_LogUnauthorizedAccessAttempt(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	expectActivityInsert(mock)
	g.LogUnauthorizedAccessAttempt(net.ParseIP("1.2.3.4"), "/api/admin/users", "no JWT")
}

func TestGateway_LogRateLimitExceeded(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	expectActivityInsert(mock)
	g.LogRateLimitExceeded("user-1", "alice", net.ParseIP("1.2.3.4"), "/api/login")
}

// ============================================================================
// LogSystemEvent direct coverage -- bumping 65%% -> 100%%
// ============================================================================

func TestGateway_LogSystemEvent_NilDB(t *testing.T) {
	t.Parallel()
	// Gateway with nil dbManager -> early return error.
	g := &Gateway{}
	err := g.LogSystemEvent(&SystemActivityEvent{EventType: "test"})
	if err == nil {
		t.Fatal("expected 'database manager not available' error")
	}
}

func TestGateway_LogSystemEvent_DBManagerWithNilPool(t *testing.T) {
	t.Parallel()
	// dbManager set but its GetDB() returns nil -> same early return.
	g := &Gateway{dbManager: &DatabaseManager{connectionPool: nil}}
	err := g.LogSystemEvent(&SystemActivityEvent{EventType: "test"})
	if err == nil {
		t.Fatal("expected 'database manager not available' error")
	}
}

func TestGateway_LogSystemEvent_DBExecError(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	mock.ExpectExec(`INSERT INTO system_activity_events`).
		WillReturnError(context.DeadlineExceeded)
	err := g.LogSystemEvent(&SystemActivityEvent{EventType: "test"})
	if err == nil {
		t.Fatal("expected error from INSERT")
	}
}
