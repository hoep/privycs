package main

// Coverage tests for posture_policy_api.go remaining validation
// branches uncovered after F-110 (Phase F-233).
//
// Targets handleUpdatePolicy bad-JSON, handleAddPolicyRule bad-JSON
// + missing-required, handleSetPostureInterval bad-JSON + range.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// ---------------------------------------------------------------------------
// handleUpdatePolicy
// ---------------------------------------------------------------------------

func TestHandleUpdatePolicy_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := NewPosturePolicyAPIHandler(&Gateway{})
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	h.handleUpdatePolicy(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid JSON") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// handleAddPolicyRule
// ---------------------------------------------------------------------------

func TestHandleAddPolicyRule_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := NewPosturePolicyAPIHandler(&Gateway{})
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	h.handleAddPolicyRule(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleAddPolicyRule_MissingFields_400(t *testing.T) {
	t.Parallel()
	h := NewPosturePolicyAPIHandler(&Gateway{})
	// Empty body satisfies JSON decode but fails the all-three-required
	// check.
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	h.handleAddPolicyRule(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "check_type") {
		t.Errorf("wording must reference required fields: %s",
			w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// handleSetPostureInterval
// ---------------------------------------------------------------------------

func TestHandleSetPostureInterval_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := NewPosturePolicyAPIHandler(&Gateway{})
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.handleSetPostureInterval(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: interval is bounded [30, 86400]. Below 30s would
// thrash agents; above 24h would let posture findings rot.
func TestHandleSetPostureInterval_TooLow_400(t *testing.T) {
	t.Parallel()
	h := NewPosturePolicyAPIHandler(&Gateway{})
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{"interval_seconds": 10}`))
	w := httptest.NewRecorder()
	h.handleSetPostureInterval(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "30 and 86400") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

func TestHandleSetPostureInterval_TooHigh_400(t *testing.T) {
	t.Parallel()
	h := NewPosturePolicyAPIHandler(&Gateway{})
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{"interval_seconds": 100000}`))
	w := httptest.NewRecorder()
	h.handleSetPostureInterval(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
