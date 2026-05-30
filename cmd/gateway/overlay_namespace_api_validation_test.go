package main

// Coverage tests for overlay_namespace_api.go validation branches
// (Phase F-268).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func newOverlayNamespaceHandler() *OverlayNamespaceAPIHandler {
	return &OverlayNamespaceAPIHandler{}
}

// ---------------------------------------------------------------------------
// HandleActivatePeer
// ---------------------------------------------------------------------------

func TestHandleActivatePeer_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newOverlayNamespaceHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.HandleActivatePeer(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleActivatePeer_MissingRequired_400(t *testing.T) {
	t.Parallel()
	h := newOverlayNamespaceHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	h.HandleActivatePeer(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleDeactivatePeer
// ---------------------------------------------------------------------------

func TestHandleDeactivatePeer_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newOverlayNamespaceHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.HandleDeactivatePeer(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleDeactivatePeer_MissingPeerID_400(t *testing.T) {
	t.Parallel()
	h := newOverlayNamespaceHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	h.HandleDeactivatePeer(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleGetNamespaceStatus
// ---------------------------------------------------------------------------

func TestHandleGetNamespaceStatus_MissingNamespace_400(t *testing.T) {
	t.Parallel()
	h := newOverlayNamespaceHandler()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"namespace": ""})
	w := httptest.NewRecorder()
	h.HandleGetNamespaceStatus(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleSyncNamespaces
// ---------------------------------------------------------------------------

func TestHandleSyncNamespaces_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newOverlayNamespaceHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.HandleSyncNamespaces(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleGetAutostartPeers
// ---------------------------------------------------------------------------

func TestHandleGetAutostartPeers_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	h := newOverlayNamespaceHandler()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""})
	w := httptest.NewRecorder()
	h.HandleGetAutostartPeers(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
