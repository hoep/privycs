package main

// Coverage tests for peers_api.go (P3 batch).
//
// Covers:
//   SendPeerControlCommand -- agent-not-connected error path (pure, no DB/WS)
//   HandleGetPeers          -- nil dbManager / DB-error branches
//   HandleDeletePeer        -- nil dbManager / invalid peer id branches

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/gorilla/mux"
)

// CONTRACT PIN: sending a control command to an agent that isn't connected
// must fail fast with a descriptive error and must NOT register a pending
// command (nothing to clean up).
func TestP3PeerApiSendPeerControlCommandAgentNotConnected(t *testing.T) {
	g := &Gateway{
		agents:      map[string]*AgentConnection{},
		agentsMutex: sync.RWMutex{},
	}

	requestID, err := g.SendPeerControlCommand("agent-missing", 1, 2, "wg0", "pubkey", "delete", "user@test.com", map[string]interface{}{"command": "noop"})
	if err == nil {
		t.Fatal("expected error when agent is not connected")
	}
	if requestID != "" {
		t.Errorf("expected empty requestID on error, got %q", requestID)
	}
}

// CONTRACT PIN: HandleGetPeers must 500 (not panic) when the Gateway has no
// DatabaseManager wired up at all.
func TestP3PeerApiHandleGetPeersNilDBManager(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/peers", nil)
	w := httptest.NewRecorder()
	g.HandleGetPeers(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500 with nil dbManager, got %d", w.Code)
	}
}

// With a DB present but every query failing (sqlmock has no expectations
// registered), the peers list query fails and the handler must 500.
func TestP3PeerApiHandleGetPeersDBError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/peers", nil)
	w := httptest.NewRecorder()
	g.HandleGetPeers(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500 on DB query error, got %d body=%s", w.Code, w.Body.String())
	}
}

// CONTRACT PIN: HandleDeletePeer must 500 (not panic) when the Gateway has
// no DatabaseManager wired up at all.
func TestP3PeerApiHandleDeletePeerNilDBManager(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/peers/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleDeletePeer(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500 with nil dbManager, got %d", w.Code)
	}
}

// CONTRACT PIN: a non-numeric peer id must 400 before any DB interaction.
func TestP3PeerApiHandleDeletePeerInvalidID(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/peers/notanumber", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "notanumber"})
	w := httptest.NewRecorder()
	g.HandleDeletePeer(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 on invalid peer id, got %d", w.Code)
	}
}
