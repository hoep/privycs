package main

// Coverage for cmd/gateway/peers_api.go:
//   HandleGetPeers, HandleGetPeer, HandleDeletePeer (branches that return
//   before or at the first DB call), and SendPeerControlCommand (pure,
//   agent-map driven).

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// TestP2PeerApiHandleGetPeersNoDBManager verifies a 500 is returned when
// g.dbManager is nil, before any query is attempted.
func TestP2PeerApiHandleGetPeersNoDBManager(t *testing.T) {
	g := &Gateway{}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/peers", nil)
	rec := httptest.NewRecorder()

	g.HandleGetPeers(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

// TestP2PeerApiHandleGetPeersQueryError verifies a 500 is returned when the
// underlying query fails (sqlmock has no expectations configured, so any
// query is rejected).
func TestP2PeerApiHandleGetPeersQueryError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/peers", nil)
	rec := httptest.NewRecorder()

	g.HandleGetPeers(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

// TestP2PeerApiHandleGetPeerNoDBManager verifies a 500 when dbManager is nil.
func TestP2PeerApiHandleGetPeerNoDBManager(t *testing.T) {
	g := &Gateway{}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/peers/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleGetPeer(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

// TestP2PeerApiHandleGetPeerInvalidID verifies a 400 for a non-numeric or
// non-positive peer id, before any DB call.
func TestP2PeerApiHandleGetPeerInvalidID(t *testing.T) {
	tests := []struct {
		name string
		id   string
	}{
		{"non_numeric", "abc"},
		{"zero", "0"},
		{"negative", "-5"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := &Gateway{dbManager: newSQLMockDBManager(t)}

			req := httptest.NewRequest(http.MethodGet, "/api/v1/peers/"+tt.id, nil)
			req = mux.SetURLVars(req, map[string]string{"id": tt.id})
			rec := httptest.NewRecorder()

			g.HandleGetPeer(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
			}
		})
	}
}

// TestP2PeerApiHandleGetPeerQueryError verifies a valid id with a query
// failure (sqlmock has no expectations) surfaces as a non-2xx error status
// (not a panic).
func TestP2PeerApiHandleGetPeerQueryError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/peers/42", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "42"})
	rec := httptest.NewRecorder()

	g.HandleGetPeer(rec, req)

	if rec.Code < 400 {
		t.Errorf("status = %d, want a 4xx/5xx error status", rec.Code)
	}
}

// TestP2PeerApiHandleDeletePeerNoDBManager verifies a 500 when dbManager is
// nil.
func TestP2PeerApiHandleDeletePeerNoDBManager(t *testing.T) {
	g := &Gateway{}

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/peers/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleDeletePeer(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

// TestP2PeerApiHandleDeletePeerInvalidID verifies a 400 for a non-numeric
// peer id, before any DB call.
func TestP2PeerApiHandleDeletePeerInvalidID(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/peers/abc", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.HandleDeletePeer(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

// TestP2PeerApiHandleDeletePeerLookupError verifies that with a valid id and
// a mock DB with no expectations set, the peer-details lookup fails and the
// handler surfaces a database error rather than panicking. The twin-clone
// guard (enforceNotManagedTwinClone) resolves interfaceID=0 first (its own
// lookup errors are swallowed), which short-circuits its own DB query.
func TestP2PeerApiHandleDeletePeerLookupError(t *testing.T) {
	g := &Gateway{
		dbManager: newSQLMockDBManager(t),
		agents:    map[string]*AgentConnection{},
	}

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/peers/7", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "7"})
	rec := httptest.NewRecorder()

	g.HandleDeletePeer(rec, req)

	if rec.Code < 400 {
		t.Errorf("status = %d, want a 4xx/5xx error status", rec.Code)
	}
}

// TestP2PeerApiSendPeerControlCommandAgentNotConnected verifies the pure
// not-connected branch: no agents map entry -> error, no request tracked.
func TestP2PeerApiSendPeerControlCommandAgentNotConnected(t *testing.T) {
	g := &Gateway{
		agents:       map[string]*AgentConnection{},
		peerCommands: map[string]*PeerCommandContext{},
	}

	reqID, err := g.SendPeerControlCommand("missing-agent", 1, 2, "wg0", "pubkey", "delete", "user@example.com", map[string]interface{}{"command": "remove"})

	if err == nil {
		t.Fatal("expected error for disconnected agent, got nil")
	}
	if reqID != "" {
		t.Errorf("requestID = %q, want empty string on error", reqID)
	}
	if len(g.peerCommands) != 0 {
		t.Errorf("expected no tracked commands, got %d", len(g.peerCommands))
	}
}
