package main

// Coverage tests for routing_api_routes_groups.go validation
// branches that return BEFORE any repo call (Phase F-234).
//
// All 10 group handlers share the same shape: validate UUID/JSON/IDs,
// then hit the repo. We cover the validation prefix; repo nil is safe
// because none of the asserted branches reach it.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// ---------------------------------------------------------------------------
// handleGetAgentGroup
// ---------------------------------------------------------------------------

func TestHandleGetAgentGroup_BadUUID_400(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-uuid"})
	w := httptest.NewRecorder()
	handleGetAgentGroup(w, req, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// handleCreateAgentGroup
// ---------------------------------------------------------------------------

func TestHandleCreateAgentGroup_BadJSON_400(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	handleCreateAgentGroup(w, req, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// handleUpdateAgentGroup
// ---------------------------------------------------------------------------

func TestHandleUpdateAgentGroup_BadUUID_400(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-uuid"})
	w := httptest.NewRecorder()
	handleUpdateAgentGroup(w, req, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleUpdateAgentGroup_BadJSON_400(t *testing.T) {
	t.Parallel()
	// Valid UUID so we get past the first check, then fail on JSON.
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{
		"id": "11111111-1111-1111-1111-111111111111",
	})
	w := httptest.NewRecorder()
	handleUpdateAgentGroup(w, req, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// handleDeleteAgentGroup
// ---------------------------------------------------------------------------

func TestHandleDeleteAgentGroup_BadUUID_400(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-uuid"})
	w := httptest.NewRecorder()
	handleDeleteAgentGroup(w, req, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// handleGetGroupMembers
// ---------------------------------------------------------------------------

func TestHandleGetGroupMembers_BadUUID_400(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-uuid"})
	w := httptest.NewRecorder()
	handleGetGroupMembers(w, req, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// handleAddAgentToGroup
// ---------------------------------------------------------------------------

func TestHandleAddAgentToGroup_BadUUID_400(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-uuid"})
	w := httptest.NewRecorder()
	handleAddAgentToGroup(w, req, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleAddAgentToGroup_BadJSON_400(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{
		"id": "11111111-1111-1111-1111-111111111111",
	})
	w := httptest.NewRecorder()
	handleAddAgentToGroup(w, req, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleAddAgentToGroup_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{"agent_id":""}`))
	req = mux.SetURLVars(req, map[string]string{
		"id": "11111111-1111-1111-1111-111111111111",
	})
	w := httptest.NewRecorder()
	handleAddAgentToGroup(w, req, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// handleRemoveAgentFromGroup
// ---------------------------------------------------------------------------

func TestHandleRemoveAgentFromGroup_BadUUID_400(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{
		"groupId": "not-a-uuid",
		"agentId": "a-1",
	})
	w := httptest.NewRecorder()
	handleRemoveAgentFromGroup(w, req, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleRemoveAgentFromGroup_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{
		"groupId": "11111111-1111-1111-1111-111111111111",
		"agentId": "",
	})
	w := httptest.NewRecorder()
	handleRemoveAgentFromGroup(w, req, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// handleGetAgentRoutes
// ---------------------------------------------------------------------------

func TestHandleGetAgentRoutes_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": ""})
	w := httptest.NewRecorder()
	handleGetAgentRoutes(w, req, nil, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
