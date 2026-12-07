package main

import (
	"database/sql"
	"errors"
	"sync"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// Not parallel: notifyExitWentOffline is a package-level seam.

// ---------------------------------------------------------------------------
// PeerStatusManager: connection-lost callback fires only on true -> false
// ---------------------------------------------------------------------------

func ffPSM(oldConnected, newConnected bool) *PeerStatusManager {
	const key = "peer:agent-1|AT-VIE-MV-101|pub"
	return &PeerStatusManager{
		peerStates: map[string]*PeerStatusState{
			key: {AgentID: "agent-1", InterfaceName: "AT-VIE-MV-101", IsConnected: oldConnected, HealthStatus: "healthy"},
		},
		pendingChanges: map[string]*PendingStatusChange{
			key: {PeerKey: key, OldConnected: oldConnected, NewConnected: newConnected, OldHealth: "healthy", NewHealth: "offline"},
		},
	}
}

func TestPeerStatusManager_ConnectionLostCallbackOnDisconnect(t *testing.T) {
	psm := ffPSM(true, false)
	got := make(chan [2]string, 1)
	psm.SetConnectionLostCallback(func(agentID, iface string) { got <- [2]string{agentID, iface} })

	psm.commitStatusChange("peer:agent-1|AT-VIE-MV-101|pub", nil)

	select {
	case v := <-got:
		if v != [2]string{"agent-1", "AT-VIE-MV-101"} {
			t.Errorf("callback args = %v", v)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("connection-lost callback not called on a confirmed disconnect")
	}
}

func TestPeerStatusManager_ConnectionLostCallbackNotOnReconnect(t *testing.T) {
	psm := ffPSM(false, true)
	var mu sync.Mutex
	called := false
	psm.SetConnectionLostCallback(func(string, string) { mu.Lock(); called = true; mu.Unlock() })

	psm.commitStatusChange("peer:agent-1|AT-VIE-MV-101|pub", nil)
	time.Sleep(100 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()
	if called {
		t.Error("callback must not fire when a connection comes back")
	}
}

// ---------------------------------------------------------------------------
// Gateway: handleExitConnectionLost
// ---------------------------------------------------------------------------

func ffGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock, *[]ExitHealthChangeEvent) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	g := &Gateway{dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}}}

	orig := notifyExitWentOffline
	t.Cleanup(func() { notifyExitWentOffline = orig })
	events := &[]ExitHealthChangeEvent{}
	notifyExitWentOffline = func(_ *Gateway, e ExitHealthChangeEvent) { *events = append(*events, e) }
	return g, mock, events
}

const ffStatusQuery = `SELECT COALESCE\(health_status, 'unknown'\)\s+FROM wireguard_peers`

func TestHandleExitConnectionLost_ExitGoesOfflineAndReroutes(t *testing.T) {
	g, mock, events := ffGateway(t)
	mock.ExpectQuery(ffStatusQuery).WithArgs("AT-VIE-MV-101", "agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"s"}).AddRow("healthy"))
	mock.ExpectExec(`UPDATE wireguard_peers`).
		WithArgs("offline", false, float64(0), "AT-VIE-MV-101", "agent-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	g.handleExitConnectionLost("agent-1", "AT-VIE-MV-101")

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("exit not marked offline: %v", err)
	}
	if len(*events) != 1 || (*events)[0].PeerName != "AT-VIE-MV-101" ||
		(*events)[0].OldStatus != "healthy" || (*events)[0].NewStatus != "offline" {
		t.Errorf("events = %+v, want one healthy -> offline for AT-VIE-MV-101", *events)
	}
}

func TestHandleExitConnectionLost_NotAnExit(t *testing.T) {
	g, mock, events := ffGateway(t)
	mock.ExpectQuery(ffStatusQuery).WillReturnError(sql.ErrNoRows)

	g.handleExitConnectionLost("agent-1", "wgShield1")

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
	if len(*events) != 0 {
		t.Errorf("a non-exit interface must not trigger a reroute: %+v", *events)
	}
}

func TestHandleExitConnectionLost_AlreadyOffline(t *testing.T) {
	g, mock, events := ffGateway(t)
	mock.ExpectQuery(ffStatusQuery).WillReturnRows(sqlmock.NewRows([]string{"s"}).AddRow("offline"))

	g.handleExitConnectionLost("agent-1", "AT-VIE-MV-101")

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
	if len(*events) != 0 {
		t.Errorf("an exit already offline must not be rerouted again: %+v", *events)
	}
}

func TestHandleExitConnectionLost_UpdateFails(t *testing.T) {
	g, mock, events := ffGateway(t)
	mock.ExpectQuery(ffStatusQuery).WillReturnRows(sqlmock.NewRows([]string{"s"}).AddRow("healthy"))
	mock.ExpectExec(`UPDATE wireguard_peers`).WillReturnError(errors.New("boom"))

	g.handleExitConnectionLost("agent-1", "AT-VIE-MV-101")

	if len(*events) != 0 {
		t.Errorf("no reroute when the offline mark could not be stored: %+v", *events)
	}
}

func TestHandleExitConnectionLost_NoDatabaseOrInput(t *testing.T) {
	(&Gateway{}).handleExitConnectionLost("agent-1", "AT-VIE-MV-101")
	g, _, events := ffGateway(t)
	g.handleExitConnectionLost("", "AT-VIE-MV-101")
	g.handleExitConnectionLost("agent-1", "")
	if len(*events) != 0 {
		t.Errorf("unexpected events: %+v", *events)
	}
}
