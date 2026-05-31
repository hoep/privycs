package main

// Coverage tests for shield_api.go validation branches (Phase F-284).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func TestHandleChangeShieldExit_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"peer_id": "1"})
	w := httptest.NewRecorder()
	g.HandleChangeShieldExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: new_exit_peer_id must be > 0. Zero or negative
// short-circuits BEFORE the dbManager.GetDB() lookup.
func TestHandleChangeShieldExit_ZeroExitPeerID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"peer_id": "1"})
	w := httptest.NewRecorder()
	g.HandleChangeShieldExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
