package main

// Coverage tests for mtu_discovery_api.go validation branches
// (Phase F-298).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func TestHandleMTUDiscoveryStart_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.HandleMTUDiscoveryStart(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleMTUDiscoveryStart_NoTargets_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.HandleMTUDiscoveryStart(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
