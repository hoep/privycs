package main

// Coverage tests for wireguard_api_routes.go validation branches
// (Phase F-258).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func newWGAPIHandler() *WireGuardAPIHandler {
	return &WireGuardAPIHandler{}
}

// ---------------------------------------------------------------------------
// LookupPeerByPublicKey
// ---------------------------------------------------------------------------

func TestLookupPeerByPublicKey_Missing_400(t *testing.T) {
	t.Parallel()
	h := newWGAPIHandler()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.LookupPeerByPublicKey(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// UpdatePeerHandshake
// ---------------------------------------------------------------------------

func TestUpdatePeerHandshake_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newWGAPIHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.UpdatePeerHandshake(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestUpdatePeerHandshake_MissingPublicKey_400(t *testing.T) {
	t.Parallel()
	h := newWGAPIHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	h.UpdatePeerHandshake(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// SyncInterfacePeers
// ---------------------------------------------------------------------------

func TestSyncInterfacePeers_BadID_400(t *testing.T) {
	t.Parallel()
	h := newWGAPIHandler()
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"interface_id": "abc"})
	w := httptest.NewRecorder()
	h.SyncInterfacePeers(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// GetInterfaceStatus
// ---------------------------------------------------------------------------

func TestGetInterfaceStatus_BadID_400(t *testing.T) {
	t.Parallel()
	h := newWGAPIHandler()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"interface_id": "abc"})
	w := httptest.NewRecorder()
	h.GetInterfaceStatus(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandlePeerConnectHook / HandlePeerDisconnectHook
// ---------------------------------------------------------------------------

func TestHandlePeerConnectHook_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newWGAPIHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.HandlePeerConnectHook(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandlePeerConnectHook_MissingPublicKey_400(t *testing.T) {
	t.Parallel()
	h := newWGAPIHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	h.HandlePeerConnectHook(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandlePeerDisconnectHook_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newWGAPIHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.HandlePeerDisconnectHook(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandlePeerDisconnectHook_MissingPublicKey_400(t *testing.T) {
	t.Parallel()
	h := newWGAPIHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	h.HandlePeerDisconnectHook(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
