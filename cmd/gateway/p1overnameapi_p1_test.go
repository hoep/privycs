package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// p1overnameapiNewHandler builds a minimal OverlayNamespaceAPIHandler backed by a
// sqlmock DB (no expectations registered -> any query errors).
func p1overnameapiNewHandler(t *testing.T) *OverlayNamespaceAPIHandler {
	t.Helper()
	dbm := newSQLMockDBManager(t)
	gw := &Gateway{dbManager: dbm}
	return NewOverlayNamespaceAPIHandler(dbm.GetDB, gw)
}

// TestP1OverNameApiNewOverlayNamespaceAPIHandler verifies constructor wiring.
func TestP1OverNameApiNewOverlayNamespaceAPIHandler(t *testing.T) {
	h := p1overnameapiNewHandler(t)
	if h == nil {
		t.Fatal("expected non-nil handler")
	}
	if h.getDB == nil {
		t.Fatal("expected getDB to be set")
	}
	if h.gateway == nil {
		t.Fatal("expected gateway to be set")
	}
	if h.manager == nil {
		t.Fatal("expected manager to be set")
	}
}

// TestP1OverNameApiRegisterOverlayNamespaceRoutes verifies route registration does not panic
// and the expected paths are wired.
func TestP1OverNameApiRegisterOverlayNamespaceRoutes(t *testing.T) {
	dbm := newSQLMockDBManager(t)
	gw := &Gateway{dbManager: dbm}
	authMW := NewAuthMiddleware(gw)
	router := mux.NewRouter()

	RegisterOverlayNamespaceRoutes(router, dbm.GetDB, gw, authMW)

	match := &mux.RouteMatch{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/peers/activate", nil)
	if !router.Match(req, match) {
		t.Fatal("expected /api/v1/overlay/peers/activate route to be registered")
	}
}

// TestP1OverNameApiHandleActivatePeerBadBody verifies invalid JSON body yields 400.
func TestP1OverNameApiHandleActivatePeerBadBody(t *testing.T) {
	h := p1overnameapiNewHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/peers/activate", bytes.NewBufferString("{invalid"))
	rec := httptest.NewRecorder()

	h.HandleActivatePeer(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

// TestP1OverNameApiHandleActivatePeerMissingFields verifies zero-value peer/interface IDs yield 400.
func TestP1OverNameApiHandleActivatePeerMissingFields(t *testing.T) {
	h := p1overnameapiNewHandler(t)
	body, _ := json.Marshal(ActivatePeerRequest{PeerID: 0, InterfaceID: 0})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/peers/activate", bytes.NewBuffer(body))
	rec := httptest.NewRecorder()

	h.HandleActivatePeer(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

// TestP1OverNameApiHandleActivatePeerDBError verifies a DB error surfaces as 404 (peer not found).
func TestP1OverNameApiHandleActivatePeerDBError(t *testing.T) {
	h := p1overnameapiNewHandler(t)
	body, _ := json.Marshal(ActivatePeerRequest{PeerID: 1, InterfaceID: 1})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/peers/activate", bytes.NewBuffer(body))
	rec := httptest.NewRecorder()

	h.HandleActivatePeer(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

// TestP1OverNameApiHandleDeactivatePeerBadBody verifies invalid JSON body yields 400.
func TestP1OverNameApiHandleDeactivatePeerBadBody(t *testing.T) {
	h := p1overnameapiNewHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/peers/deactivate", bytes.NewBufferString("{invalid"))
	rec := httptest.NewRecorder()

	h.HandleDeactivatePeer(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

// TestP1OverNameApiHandleDeactivatePeerMissingFields verifies zero peer_id yields 400.
func TestP1OverNameApiHandleDeactivatePeerMissingFields(t *testing.T) {
	h := p1overnameapiNewHandler(t)
	body, _ := json.Marshal(DeactivatePeerRequest{PeerID: 0})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/peers/deactivate", bytes.NewBuffer(body))
	rec := httptest.NewRecorder()

	h.HandleDeactivatePeer(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

// TestP1OverNameApiHandleDeactivatePeerDBError verifies a DB error surfaces as 404.
func TestP1OverNameApiHandleDeactivatePeerDBError(t *testing.T) {
	h := p1overnameapiNewHandler(t)
	body, _ := json.Marshal(DeactivatePeerRequest{PeerID: 1})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/peers/deactivate", bytes.NewBuffer(body))
	rec := httptest.NewRecorder()

	h.HandleDeactivatePeer(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

// TestP1OverNameApiHandleGetNamespaceStatusMissingNamespace verifies missing namespace var yields 400.
func TestP1OverNameApiHandleGetNamespaceStatusMissingNamespace(t *testing.T) {
	h := p1overnameapiNewHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/namespaces//status", nil)
	req = mux.SetURLVars(req, map[string]string{"namespace": ""})
	rec := httptest.NewRecorder()

	h.HandleGetNamespaceStatus(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

// TestP1OverNameApiHandleGetNamespaceStatusDBError verifies a DB error still returns 200 with Exists=false.
func TestP1OverNameApiHandleGetNamespaceStatusDBError(t *testing.T) {
	h := p1overnameapiNewHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/namespaces/ns0/status", nil)
	req = mux.SetURLVars(req, map[string]string{"namespace": "ns0"})
	rec := httptest.NewRecorder()

	h.HandleGetNamespaceStatus(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var status NamespaceStatus
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if status.Exists {
		t.Fatalf("expected Exists=false on DB error path")
	}
}

// TestP1OverNameApiHandleCleanupOrphanedNamespacesDBError verifies a manager DB error yields 500.
func TestP1OverNameApiHandleCleanupOrphanedNamespacesDBError(t *testing.T) {
	h := p1overnameapiNewHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/namespaces/cleanup", nil)
	rec := httptest.NewRecorder()

	h.HandleCleanupOrphanedNamespaces(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

// TestP1OverNameApiHandleSyncNamespacesBadBody verifies invalid JSON body yields 400.
func TestP1OverNameApiHandleSyncNamespacesBadBody(t *testing.T) {
	h := p1overnameapiNewHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/namespaces/sync", bytes.NewBufferString("{invalid"))
	rec := httptest.NewRecorder()

	h.HandleSyncNamespaces(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

// TestP1OverNameApiHandleSyncNamespacesDBError verifies a downstream DB error yields 500.
func TestP1OverNameApiHandleSyncNamespacesDBError(t *testing.T) {
	h := p1overnameapiNewHandler(t)
	body, _ := json.Marshal(SyncRequest{AgentID: "agent-1", Namespaces: nil})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/namespaces/sync", bytes.NewBuffer(body))
	rec := httptest.NewRecorder()

	h.HandleSyncNamespaces(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

// TestP1OverNameApiHandleGetAutostartPeersMissingAgentID verifies missing agent_id var yields 400.
func TestP1OverNameApiHandleGetAutostartPeersMissingAgentID(t *testing.T) {
	h := p1overnameapiNewHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/namespaces/autostart/", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""})
	rec := httptest.NewRecorder()

	h.HandleGetAutostartPeers(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

// TestP1OverNameApiHandleGetAutostartPeersDBError verifies a DB error yields 500.
func TestP1OverNameApiHandleGetAutostartPeersDBError(t *testing.T) {
	h := p1overnameapiNewHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/namespaces/autostart/agent-1", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	rec := httptest.NewRecorder()

	h.HandleGetAutostartPeers(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}
