package main

// Coverage tests for posture_policy_api.go (Phase F-110).
//
// Targets:
//   NewPosturePolicyAPIHandler  -- trivial constructor
//   sendJSON / sendError        -- pure helpers
//   handleCreatePolicy          -- bad JSON / missing name validation

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNewPosturePolicyAPIHandler_BasicConstruction(t *testing.T) {
	t.Parallel()
	h := NewPosturePolicyAPIHandler(&Gateway{})
	if h == nil {
		t.Fatal("constructor returned nil")
	}
}

func TestPosturePolicy_SendJSON(t *testing.T) {
	t.Parallel()
	h := NewPosturePolicyAPIHandler(&Gateway{})
	w := httptest.NewRecorder()
	h.sendJSON(w, http.StatusAccepted, map[string]string{"k": "v"})
	if w.Code != http.StatusAccepted {
		t.Errorf("status: got %d", w.Code)
	}
	if w.Header().Get("Content-Type") != "application/json" {
		t.Errorf("Content-Type")
	}
	if !strings.Contains(w.Body.String(), `"k":"v"`) {
		t.Errorf("body: %s", w.Body.String())
	}
}

func TestPosturePolicy_SendError(t *testing.T) {
	t.Parallel()
	h := NewPosturePolicyAPIHandler(&Gateway{})
	w := httptest.NewRecorder()
	h.sendError(w, http.StatusUnprocessableEntity, "nope")
	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("status: got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"success":false`) ||
		!strings.Contains(w.Body.String(), `"error":"nope"`) {
		t.Errorf("body shape: %s", w.Body.String())
	}
}

// =========================================================================
// handleCreatePolicy
// =========================================================================

func TestHandleCreatePolicy_BadJSONReturns400(t *testing.T) {
	t.Parallel()
	h := NewPosturePolicyAPIHandler(&Gateway{})
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/posture-policies",
		bytes.NewBufferString("{not-json"))
	w := httptest.NewRecorder()
	h.handleCreatePolicy(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid JSON") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleCreatePolicy_MissingNameReturns400(t *testing.T) {
	t.Parallel()
	h := NewPosturePolicyAPIHandler(&Gateway{})
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/posture-policies",
		bytes.NewBufferString(`{"description":"x"}`))
	w := httptest.NewRecorder()
	h.handleCreatePolicy(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "name is required") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}
