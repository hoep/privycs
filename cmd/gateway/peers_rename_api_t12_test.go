package main

// Coverage tests for cmd/gateway/peers_rename_api.go (HandleRenamePeer).
// Driven via httptest + sqlmock; unique prefix TestT12A.

import (
	"bytes"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

func t12ARenameGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{
		dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
		agents:    map[string]*AgentConnection{},
		// HandleRenamePeer dispatches rename_overlay_namespace on the TRACKED path,
		// which touches g.commandTracker. Without one it nil-panics. Mirrors
		// ctdGateway (command_tracked_dispatch_test.go).
		commandTracker: &CommandTracker{
			db:          db,
			commands:    make(map[uuid.UUID]*Command),
			agentIndex:  make(map[string][]uuid.UUID),
			stopMonitor: make(chan struct{}),
		},
	}, mock
}

func t12ARenameReq(peerID, body string) *http.Request {
	req := httptest.NewRequest(http.MethodPut, "/api/v1/peers/"+peerID+"/rename", bytes.NewBufferString(body))
	return mux.SetURLVars(req, map[string]string{"id": peerID})
}

func TestT12ARenamePeer_DBManagerNil_500(t *testing.T) {
	g := &Gateway{}
	req := t12ARenameReq("7", `{"new_peer_name":"new1"}`)
	w := httptest.NewRecorder()

	g.HandleRenamePeer(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestT12ARenamePeer_InvalidPeerID_400(t *testing.T) {
	g, _ := t12ARenameGateway(t)
	req := t12ARenameReq("not-a-number", `{"new_peer_name":"new1"}`)
	w := httptest.NewRecorder()

	g.HandleRenamePeer(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestT12ARenamePeer_InvalidJSON_400(t *testing.T) {
	g, _ := t12ARenameGateway(t)
	req := t12ARenameReq("7", `{invalid`)
	w := httptest.NewRecorder()

	g.HandleRenamePeer(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestT12ARenamePeer_EmptyNewName_400(t *testing.T) {
	g, _ := t12ARenameGateway(t)
	req := t12ARenameReq("7", `{"new_peer_name":""}`)
	w := httptest.NewRecorder()

	g.HandleRenamePeer(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestT12ARenamePeer_PeerNotFound_404(t *testing.T) {
	g, mock := t12ARenameGateway(t)
	mock.ExpectQuery(`FROM wireguard_peers`).WithArgs(7).WillReturnError(sql.ErrNoRows)

	req := t12ARenameReq("7", `{"new_peer_name":"new1"}`)
	w := httptest.NewRecorder()

	g.HandleRenamePeer(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestT12ARenamePeer_LookupDBError_500(t *testing.T) {
	g, mock := t12ARenameGateway(t)
	mock.ExpectQuery(`FROM wireguard_peers`).WithArgs(7).WillReturnError(sql.ErrConnDone)

	req := t12ARenameReq("7", `{"new_peer_name":"new1"}`)
	w := httptest.NewRecorder()

	g.HandleRenamePeer(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func t12ARenameDetailRows(peerName, peerType string, interfaceID int, agentID string) *sqlmock.Rows {
	return sqlmock.NewRows([]string{"peer_name", "peer_type", "id", "agent_id", "network_namespace"}).
		AddRow(peerName, peerType, interfaceID, agentID, nil)
}

func TestT12ARenamePeer_NotVpnExit_400(t *testing.T) {
	g, mock := t12ARenameGateway(t)
	mock.ExpectQuery(`FROM wireguard_peers`).WithArgs(7).
		WillReturnRows(t12ARenameDetailRows("oldname", "vpn_client", 1, "agent-1"))

	req := t12ARenameReq("7", `{"new_peer_name":"new1"}`)
	w := httptest.NewRecorder()

	g.HandleRenamePeer(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "vpn_exit") {
		t.Fatalf("expected vpn_exit message, got %s", w.Body.String())
	}
}

func TestT12ARenamePeer_SameName_400(t *testing.T) {
	g, mock := t12ARenameGateway(t)
	mock.ExpectQuery(`FROM wireguard_peers`).WithArgs(7).
		WillReturnRows(t12ARenameDetailRows("same", "vpn_exit", 1, "agent-1"))

	req := t12ARenameReq("7", `{"new_peer_name":"same"}`)
	w := httptest.NewRecorder()

	g.HandleRenamePeer(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestT12ARenamePeer_NameConflict_409(t *testing.T) {
	g, mock := t12ARenameGateway(t)
	mock.ExpectQuery(`FROM wireguard_peers`).WithArgs(7).
		WillReturnRows(t12ARenameDetailRows("oldname", "vpn_exit", 1, "agent-1"))
	mock.ExpectQuery(`SELECT id FROM wireguard_peers WHERE peer_name`).WithArgs("taken").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(99))

	req := t12ARenameReq("7", `{"new_peer_name":"taken"}`)
	w := httptest.NewRecorder()

	g.HandleRenamePeer(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestT12ARenamePeer_NameConflictCheckDBError_500(t *testing.T) {
	g, mock := t12ARenameGateway(t)
	mock.ExpectQuery(`FROM wireguard_peers`).WithArgs(7).
		WillReturnRows(t12ARenameDetailRows("oldname", "vpn_exit", 1, "agent-1"))
	mock.ExpectQuery(`SELECT id FROM wireguard_peers WHERE peer_name`).WithArgs("new1").
		WillReturnError(sql.ErrConnDone)

	req := t12ARenameReq("7", `{"new_peer_name":"new1"}`)
	w := httptest.NewRecorder()

	g.HandleRenamePeer(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestT12ARenamePeer_AgentOffline_503(t *testing.T) {
	g, mock := t12ARenameGateway(t)
	mock.ExpectQuery(`FROM wireguard_peers`).WithArgs(7).
		WillReturnRows(t12ARenameDetailRows("oldname", "vpn_exit", 1, "agent-offline"))
	mock.ExpectQuery(`SELECT id FROM wireguard_peers WHERE peer_name`).WithArgs("new1").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectExec(`UPDATE wireguard_peers`).WithArgs(7).
		WillReturnResult(sqlmock.NewResult(0, 1))
	// The tracked dispatch PERSISTS the command before discovering the agent is
	// offline. That row is the point: the attempt is now recorded (and
	// dead-letter-eligible) instead of vanishing. The handler still reverts and
	// still answers 503.
	mock.ExpectExec(`INSERT INTO commands`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	// revert query on agent-offline path
	mock.ExpectExec(`UPDATE wireguard_peers`).WithArgs(7).
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := t12ARenameReq("7", `{"new_peer_name":"new1"}`)
	w := httptest.NewRecorder()

	g.HandleRenamePeer(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestT12ARenamePeer_MarkPendingRenameDBError_500(t *testing.T) {
	g, mock := t12ARenameGateway(t)
	mock.ExpectQuery(`FROM wireguard_peers`).WithArgs(7).
		WillReturnRows(t12ARenameDetailRows("oldname", "vpn_exit", 1, "agent-1"))
	mock.ExpectQuery(`SELECT id FROM wireguard_peers WHERE peer_name`).WithArgs("new1").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectExec(`UPDATE wireguard_peers`).WithArgs(7).
		WillReturnError(sql.ErrConnDone)

	req := t12ARenameReq("7", `{"new_peer_name":"new1"}`)
	w := httptest.NewRecorder()

	g.HandleRenamePeer(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}
