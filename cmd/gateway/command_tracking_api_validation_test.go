package main

// Coverage tests for command_tracking_api.go validation branches
// (Phase F-273).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func TestHandleGetCommand_BadUUID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-uuid"})
	w := httptest.NewRecorder()
	g.handleGetCommand(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleGetAgentCommands_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""})
	w := httptest.NewRecorder()
	g.handleGetAgentCommands(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleCreateCommand_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.createCommand(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// TestHandleCreateCommand_Disabled: POST /api/v1/commands stays shut (410)
// for every caller, also an authenticated admin, until it is enabled on
// purpose.
func TestHandleCreateCommand_Disabled(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/commands", strings.NewReader(`{"command_type":"x"}`))
	req = req.WithContext(withAuthenticatedUser(req.Context(), &JWTClaims{UserID: "u-1", Email: "ops@example.test", Role: "admin"}))
	w := httptest.NewRecorder()
	g.handleCreateCommand(w, req)
	if w.Code != http.StatusGone {
		t.Fatalf("status = %d, want 410", w.Code)
	}
}
