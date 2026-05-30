package main

// Coverage tests for routing_api_assignments.go HTTP handler
// validation branches (Phase F-237).
//
// validateRouteAssignmentInput is already covered in the integration
// test; these target the HTTP-layer bad-UUID and bad-JSON branches
// in the handle* functions which return before any repo/gateway call.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// ---------------------------------------------------------------------------
// handleGetRouteAssignment
// ---------------------------------------------------------------------------

func TestHandleGetRouteAssignment_BadUUID_400(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-uuid"})
	w := httptest.NewRecorder()
	handleGetRouteAssignment(w, req, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// handleCreateRouteAssignment
// ---------------------------------------------------------------------------

func TestHandleCreateRouteAssignment_BadJSON_400(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	handleCreateRouteAssignment(w, req, nil, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: validateRouteAssignmentInput is invoked AFTER JSON
// decode and BEFORE any repo write. An invalid target_type must
// short-circuit with 400.
func TestHandleCreateRouteAssignment_InvalidTargetType_400(t *testing.T) {
	t.Parallel()
	body := `{"target_type":"telepathy"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	handleCreateRouteAssignment(w, req, nil, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// handleUpdateRouteAssignment
// ---------------------------------------------------------------------------

func TestHandleUpdateRouteAssignment_BadUUID_400(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-uuid"})
	w := httptest.NewRecorder()
	handleUpdateRouteAssignment(w, req, nil, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// handleEnableRouteAssignment
// ---------------------------------------------------------------------------

func TestHandleEnableRouteAssignment_BadUUID_400(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-uuid"})
	w := httptest.NewRecorder()
	handleEnableRouteAssignment(w, req, nil, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// handleDisableRouteAssignment
// ---------------------------------------------------------------------------

func TestHandleDisableRouteAssignment_BadUUID_400(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-uuid"})
	w := httptest.NewRecorder()
	handleDisableRouteAssignment(w, req, nil, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// handleDeleteRouteAssignment
// ---------------------------------------------------------------------------

func TestHandleDeleteRouteAssignment_BadUUID_400(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-uuid"})
	w := httptest.NewRecorder()
	handleDeleteRouteAssignment(w, req, nil, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
