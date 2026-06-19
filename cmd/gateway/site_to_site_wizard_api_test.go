package main

// Coverage tests for site_to_site_wizard_api.go (Phase F-109).
//
// Targets:
//   NewSiteToSiteWizardHandler      -- trivial constructor
//   sendJSON / sendError            -- pure helpers
//   handleCreateQuickLink           -- many validation branches

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// =========================================================================
// NewSiteToSiteWizardHandler
// =========================================================================

func TestNewSiteToSiteWizardHandler_BasicConstruction(t *testing.T) {
	t.Parallel()
	h := NewSiteToSiteWizardHandler(&Gateway{})
	if h == nil {
		t.Fatal("constructor returned nil")
	}
}

// =========================================================================
// sendJSON / sendError
// =========================================================================

func TestSiteToSite_SendJSON(t *testing.T) {
	t.Parallel()
	h := NewSiteToSiteWizardHandler(&Gateway{})
	w := httptest.NewRecorder()
	h.sendJSON(w, http.StatusCreated, map[string]string{"status": "ok"})
	if w.Code != http.StatusCreated {
		t.Errorf("status: got %d", w.Code)
	}
	if w.Header().Get("Content-Type") != "application/json" {
		t.Errorf("Content-Type wrong")
	}
	if !strings.Contains(w.Body.String(), `"status":"ok"`) {
		t.Errorf("body: %s", w.Body.String())
	}
}

func TestSiteToSite_SendError(t *testing.T) {
	t.Parallel()
	h := NewSiteToSiteWizardHandler(&Gateway{})
	w := httptest.NewRecorder()
	h.sendError(w, http.StatusBadRequest, "boom")
	if w.Code != http.StatusBadRequest {
		t.Errorf("status: got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"success":false`) {
		t.Errorf("missing success:false, got %s", w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"error":"boom"`) {
		t.Errorf("missing error msg, got %s", w.Body.String())
	}
}

// =========================================================================
// handleCreateQuickLink -- validation branches
// =========================================================================

func TestHandleCreateQuickLink_BadJSONReturns400(t *testing.T) {
	t.Parallel()
	h := NewSiteToSiteWizardHandler(&Gateway{})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/site-to-site/quick-link",
		bytes.NewBufferString("{not-json"))
	w := httptest.NewRecorder()
	h.handleCreateQuickLink(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid JSON") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleCreateQuickLink_MissingAgentIDsReturns400(t *testing.T) {
	t.Parallel()
	h := NewSiteToSiteWizardHandler(&Gateway{})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/site-to-site/quick-link",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	h.handleCreateQuickLink(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "agent_id is required") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

// REGRESSION GUARD: linking an agent to itself is a wizard footgun and
// must be rejected upfront.
func TestHandleCreateQuickLink_SameAgentBothSidesReturns400(t *testing.T) {
	t.Parallel()
	// Both sides connected so per-side validation passes and we reach the self-link check.
	h := NewSiteToSiteWizardHandler(&Gateway{agents: map[string]*AgentConnection{"a": {}}})
	body := `{"site_a":{"agent_id":"a","tunnel_address":"10.0.0.0/24"},"site_b":{"agent_id":"a","tunnel_address":"10.0.1.0/24"},"link_name":"x"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/site-to-site/quick-link",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	h.handleCreateQuickLink(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Cannot link an agent to itself") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleCreateQuickLink_MissingSubnetsReturns400(t *testing.T) {
	t.Parallel()
	h := NewSiteToSiteWizardHandler(&Gateway{})
	body := `{"site_a":{"agent_id":"a"},"site_b":{"agent_id":"b"}}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/site-to-site/quick-link",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	h.handleCreateQuickLink(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "tunnel_address is required") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

// NOTE: the former TestHandleCreateQuickLink_IdenticalSubnetsReturns400 was removed --
// the "Subnets must not overlap" exact-string identity check it guarded no longer exists
// in handleCreateQuickLink (the wizard generates distinct CIDRs by construction).
