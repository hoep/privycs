package main

// Coverage tests for network_access_api_routes_core.go validation
// branches (Phase F-269).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// Reuse newAccessHandler() from access_control_api_routes_validation_test.go.

// ---------------------------------------------------------------------------
// GrantUserNetworkAccess
// ---------------------------------------------------------------------------

func TestGrantUserNetworkAccess_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newAccessHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"user_id": "u-1"})
	w := httptest.NewRecorder()
	h.GrantUserNetworkAccess(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestGrantUserNetworkAccess_MissingNetworkID_400(t *testing.T) {
	t.Parallel()
	h := newAccessHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"user_id": "u-1"})
	w := httptest.NewRecorder()
	h.GrantUserNetworkAccess(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "network_id") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

func TestGrantUserNetworkAccess_MissingAccessType_400(t *testing.T) {
	t.Parallel()
	h := newAccessHandler()
	body := `{"network_id":"n-1"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"user_id": "u-1"})
	w := httptest.NewRecorder()
	h.GrantUserNetworkAccess(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "access_type") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// BulkGrantNetworkAccess
// ---------------------------------------------------------------------------

func TestBulkGrantNetworkAccess_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newAccessHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.BulkGrantNetworkAccess(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: bulk grant requires a non-empty user_ids array.
// An empty array would mean "grant to nobody" -- semantically
// suspicious, so we hard-fail instead of silently no-op.
func TestBulkGrantNetworkAccess_MissingUserIDs_400(t *testing.T) {
	t.Parallel()
	h := newAccessHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	h.BulkGrantNetworkAccess(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "user_ids") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

func TestBulkGrantNetworkAccess_EmptyUserIDs_400(t *testing.T) {
	t.Parallel()
	h := newAccessHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{"user_ids":[]}`))
	w := httptest.NewRecorder()
	h.BulkGrantNetworkAccess(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestBulkGrantNetworkAccess_MissingNetworkID_400(t *testing.T) {
	t.Parallel()
	h := newAccessHandler()
	body := `{"user_ids":["u-1"]}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	h.BulkGrantNetworkAccess(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestBulkGrantNetworkAccess_MissingAccessType_400(t *testing.T) {
	t.Parallel()
	h := newAccessHandler()
	body := `{"user_ids":["u-1"],"network_id":"n-1"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	h.BulkGrantNetworkAccess(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
