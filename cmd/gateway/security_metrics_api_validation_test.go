package main

// Coverage tests for security_metrics_api.go validation branches
// that return BEFORE the repo call (Phase F-287).
//
// Note: TestBanStatistics... and TestSourceSpecificMetrics... pre-
// existing integration tests panic on a nil DB. Our tests pass an
// agent_id but no from/to so the missing-required-parameters branch
// returns before any DB access.

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// ---------------------------------------------------------------------------
// handleGetSourceSpecific
// ---------------------------------------------------------------------------

// CONTRACT PIN: source allow-list is exactly {crowdsec, suricata}.
// Anything else short-circuits BEFORE the parseTimeRangeParams call
// (which could panic on missing fields with the test wiring).
func TestHandleGetSourceSpecific_InvalidSource_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{
		"agent_id": "a-1",
		"source":   "telepathy",
	})
	w := httptest.NewRecorder()
	g.handleGetSourceSpecific(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "crowdsec") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// handleGetBanStatistics
// ---------------------------------------------------------------------------

func TestHandleGetBanStatistics_MissingParams_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.handleGetBanStatistics(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleGetBanStatistics_BadFrom_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet,
		"/x?from=garbage&to=2026-01-01T00:00:00Z&interval=hour", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.handleGetBanStatistics(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleGetBanStatistics_BadTo_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet,
		"/x?from=2026-01-01T00:00:00Z&to=garbage&interval=hour", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.handleGetBanStatistics(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// handleGetBanReleaseStatistics
// ---------------------------------------------------------------------------

func TestHandleGetBanReleaseStatistics_MissingParams_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.handleGetBanReleaseStatistics(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleGetBanReleaseStatistics_BadFrom_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet,
		"/x?from=garbage&to=2026-01-01T00:00:00Z&interval=hour", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.handleGetBanReleaseStatistics(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleGetBanReleaseStatistics_BadTo_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet,
		"/x?from=2026-01-01T00:00:00Z&to=garbage&interval=hour", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.handleGetBanReleaseStatistics(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
