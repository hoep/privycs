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
	if !strings.Contains(w.Body.String(),
		"Both site_a.agent_id and site_b.agent_id are required") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

// REGRESSION GUARD: linking an agent to itself is a wizard footgun and
// must be rejected upfront.
func TestHandleCreateQuickLink_SameAgentBothSidesReturns400(t *testing.T) {
	t.Parallel()
	h := NewSiteToSiteWizardHandler(&Gateway{})
	body := `{"site_a":{"agent_id":"a","subnet":"10.0.0.0/24"},"site_b":{"agent_id":"a","subnet":"10.0.1.0/24"},"link_name":"x"}`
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
	if !strings.Contains(w.Body.String(), "Both subnets are required") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

// REGRESSION GUARD: subnet identity check is an exact-string match.
// Pinned because the upstream caller is the wizard UI which generates
// distinct CIDRs by construction -- a same-string payload signals a
// regression in the suggestion routine, not a legitimate request.
func TestHandleCreateQuickLink_IdenticalSubnetsReturns400(t *testing.T) {
	t.Parallel()
	h := NewSiteToSiteWizardHandler(&Gateway{})
	body := `{"site_a":{"agent_id":"a","subnet":"10.0.0.0/24"},"site_b":{"agent_id":"b","subnet":"10.0.0.0/24"}}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/site-to-site/quick-link",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	h.handleCreateQuickLink(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Subnets must not overlap") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}
