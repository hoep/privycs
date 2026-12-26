package main

// Coverage tests for peer_expiry_worker.go (WS5 monolith grind).
// Only the DB-error and empty-result paths of the expire* methods are
// exercised: an empty result set means the loop body never runs, so no
// command is ever dispatched to a (non-existent) agent. The constructor and
// the nil-dispatcher branch of sendExpiryNotification are pure.

import (
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// pewNewWorkerWithMock builds a PeerExpiryWorker whose Gateway is backed by a
// sqlmock *sql.DB and has no notification dispatcher (so notification dispatch
// is a no-op) and no connected agents.
func pewNewWorkerWithMock(t *testing.T) (*PeerExpiryWorker, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	g := &Gateway{
		dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
		agents:    map[string]*AgentConnection{},
	}
	w := NewPeerExpiryWorker(g)
	return w, mock
}

func TestPeerExpiry_NewPeerExpiryWorker_Defaults(t *testing.T) {
	g := &Gateway{}
	w := NewPeerExpiryWorker(g)
	if w == nil {
		t.Fatal("NewPeerExpiryWorker returned nil")
	}
	if w.gateway != g {
		t.Error("gateway not wired")
	}
	if w.stopChan == nil || w.doneChan == nil {
		t.Error("expected stop/done channels to be allocated")
	}
	if w.interval != 60*time.Second {
		t.Errorf("interval = %v, want 60s", w.interval)
	}
}

func TestPeerExpiry_ExpireWireGuardPeers_QueryError(t *testing.T) {
	w, mock := pewNewWorkerWithMock(t)
	mock.ExpectQuery("FROM wireguard_peers").WillReturnError(sql.ErrConnDone)

	w.expireWireGuardPeers() // must not panic; returns after logging
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestPeerExpiry_ExpireWireGuardPeers_NoRows(t *testing.T) {
	w, mock := pewNewWorkerWithMock(t)
	rows := sqlmock.NewRows([]string{"id", "peer_name", "public_key", "interface_id", "interface_name", "agent_id"})
	mock.ExpectQuery("FROM wireguard_peers").WillReturnRows(rows)

	// Empty result -> loop body never runs -> no agent command dispatched.
	w.expireWireGuardPeers()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestPeerExpiry_ExpireOpenVPNClients_QueryError(t *testing.T) {
	w, mock := pewNewWorkerWithMock(t)
	mock.ExpectQuery("FROM openvpn_clients").WillReturnError(sql.ErrConnDone)

	w.expireOpenVPNClients()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestPeerExpiry_ExpireOpenVPNClients_NoRows(t *testing.T) {
	w, mock := pewNewWorkerWithMock(t)
	rows := sqlmock.NewRows([]string{"id", "client_name", "interface_id", "interface_name", "agent_id"})
	mock.ExpectQuery("FROM openvpn_clients").WillReturnRows(rows)

	w.expireOpenVPNClients()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestPeerExpiry_ExpireIPSecConnections_QueryError(t *testing.T) {
	w, mock := pewNewWorkerWithMock(t)
	mock.ExpectQuery("FROM ipsec_connections").WillReturnError(sql.ErrConnDone)

	w.expireIPSecConnections()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestPeerExpiry_ExpireIPSecConnections_NoRows(t *testing.T) {
	w, mock := pewNewWorkerWithMock(t)
	rows := sqlmock.NewRows([]string{"id", "connection_name", "interface_id", "interface_name", "agent_id"})
	mock.ExpectQuery("FROM ipsec_connections").WillReturnRows(rows)

	w.expireIPSecConnections()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestPeerExpiry_SendExpiryNotification_NilDispatcher(t *testing.T) {
	// notificationDispatcher is nil -> method returns early without dispatching.
	w := NewPeerExpiryWorker(&Gateway{})
	w.sendExpiryNotification("wireguard", 7, "peer-x", "wg0") // must not panic
}

func TestPeerExpiry_RequestAccessSweep(t *testing.T) {
	(&Gateway{}).requestAccessSweep() // no worker: must not block

	g := &Gateway{accessSweep: make(chan struct{}, 1)}
	g.requestAccessSweep()
	g.requestAccessSweep() // one is pending already: must not block
	if len(g.accessSweep) != 1 {
		t.Errorf("%d sweeps pending, want 1", len(g.accessSweep))
	}
}

func TestPeerExpiry_RestoreQueryErrors(t *testing.T) {
	w, mock := pewNewWorkerWithMock(t)
	mock.ExpectQuery("FROM wireguard_peers p").WillReturnError(sql.ErrConnDone)
	mock.ExpectQuery("FROM openvpn_clients c").WillReturnError(sql.ErrConnDone)

	w.restoreWireGuardPeers()
	w.restoreOpenVPNClients()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}
