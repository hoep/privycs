package main

// Coverage tests for agent_config_admin_mutate/query validation
// branches (Phase F-213).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func TestHandleResolveDrift_BadDriftID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{"resolution":"accept"}`))
	req = mux.SetURLVars(req, map[string]string{
		"agent_id": "a-1", "drift_id": "abc",
	})
	w := httptest.NewRecorder()
	g.handleResolveDrift(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleResolveDrift_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{
		"agent_id": "a-1", "drift_id": "42",
	})
	w := httptest.NewRecorder()
	g.handleResolveDrift(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleRollbackConfig_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.handleRollbackConfig(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleUpdateAgentConfig_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{
		"agent_id": "a-1", "module": "x",
	})
	w := httptest.NewRecorder()
	g.handleUpdateAgentConfig(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
