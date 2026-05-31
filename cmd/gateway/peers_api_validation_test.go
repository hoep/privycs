package main

// Coverage tests for peers_api.go validation branches (Phase F-275).
//
// All three handlers (Get/Update/Delete) require a non-nil dbManager
// before any other check, so we use the gwWithMockDB helper which
// wires sqlmock. The bad-peer-ID branch returns BEFORE any DB query,
// so no mock expectations are needed.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// ---------------------------------------------------------------------------
// HandleGetPeer
// ---------------------------------------------------------------------------

func TestHandleGetPeer_NoDB_500(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleGetPeer(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

func TestHandleGetPeer_BadID_400(t *testing.T) {
	t.Parallel()
	gw, _ := gwWithMockDB(t)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	gw.HandleGetPeer(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: peerID must be > 0. A zero or negative value would
// silently match no row in postgres -- reject up front instead.
func TestHandleGetPeer_ZeroID_400(t *testing.T) {
	t.Parallel()
	gw, _ := gwWithMockDB(t)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "0"})
	w := httptest.NewRecorder()
	gw.HandleGetPeer(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleUpdatePeer
// ---------------------------------------------------------------------------

func TestHandleUpdatePeer_NoDB_500(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleUpdatePeer(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

func TestHandleUpdatePeer_BadID_400(t *testing.T) {
	t.Parallel()
	gw, _ := gwWithMockDB(t)
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	gw.HandleUpdatePeer(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleDeletePeer
// ---------------------------------------------------------------------------

func TestHandleDeletePeer_NoDB_500(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleDeletePeer(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

func TestHandleDeletePeer_BadID_400(t *testing.T) {
	t.Parallel()
	gw, _ := gwWithMockDB(t)
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	gw.HandleDeletePeer(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
