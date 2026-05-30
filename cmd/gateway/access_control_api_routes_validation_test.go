package main

// Coverage tests for access_control_api_routes.go validation
// branches that return BEFORE NewAccessControlRepository(h.repo.db)
// (Phase F-241).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func newAccessHandler() *NetworkAccessAPIHandler {
	return &NetworkAccessAPIHandler{}
}

// ---------------------------------------------------------------------------
// CreateNetworkGroup
// ---------------------------------------------------------------------------

func TestCreateNetworkGroup_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newAccessHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.CreateNetworkGroup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestCreateNetworkGroup_MissingGroupName_400(t *testing.T) {
	t.Parallel()
	h := newAccessHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	h.CreateNetworkGroup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "group_name") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// UpdateNetworkGroup
// ---------------------------------------------------------------------------

func TestUpdateNetworkGroup_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newAccessHandler()
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"group_id": "g1"})
	w := httptest.NewRecorder()
	h.UpdateNetworkGroup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestUpdateNetworkGroup_MissingGroupName_400(t *testing.T) {
	t.Parallel()
	h := newAccessHandler()
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"group_id": "g1"})
	w := httptest.NewRecorder()
	h.UpdateNetworkGroup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// AddNetworkToGroup
// ---------------------------------------------------------------------------

func TestAddNetworkToGroup_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newAccessHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"group_id": "g1"})
	w := httptest.NewRecorder()
	h.AddNetworkToGroup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestAddNetworkToGroup_MissingNetworkID_400(t *testing.T) {
	t.Parallel()
	h := newAccessHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"group_id": "g1"})
	w := httptest.NewRecorder()
	h.AddNetworkToGroup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "network_id") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// GrantAccessFromMatrix
// ---------------------------------------------------------------------------

func TestGrantAccessFromMatrix_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newAccessHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.GrantAccessFromMatrix(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
