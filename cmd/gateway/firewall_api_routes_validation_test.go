package main

// Coverage tests for firewall_api_routes.go validation branches
// (Phase F-256).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func newFirewallHandler() *FirewallAPIHandler {
	return &FirewallAPIHandler{}
}

// ---------------------------------------------------------------------------
// SyncUserFirewallRules
// ---------------------------------------------------------------------------

func TestSyncUserFirewallRules_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newFirewallHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"user_id": "u-1"})
	w := httptest.NewRecorder()
	h.SyncUserFirewallRules(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// TestFirewallAccess
// ---------------------------------------------------------------------------

func TestTestFirewallAccess_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newFirewallHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.TestFirewallAccess(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestTestFirewallAccess_MissingUserID_400(t *testing.T) {
	t.Parallel()
	h := newFirewallHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	h.TestFirewallAccess(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "user_id") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

func TestTestFirewallAccess_MissingDestinationIP_400(t *testing.T) {
	t.Parallel()
	h := newFirewallHandler()
	body := `{"user_id":"u-1"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	h.TestFirewallAccess(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "destination_ip") {
		t.Errorf("wording: %s", w.Body.String())
	}
}
