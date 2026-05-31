package main

// Coverage tests for alerts_handler.go validation branches
// (Phase F-290).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newAlertsHandler() *AlertsHandler {
	return &AlertsHandler{}
}

// ---------------------------------------------------------------------------
// CreateAlert
// ---------------------------------------------------------------------------

func TestAlertsHandler_CreateAlert_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newAlertsHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.CreateAlert(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// AcknowledgeAlert
// ---------------------------------------------------------------------------

func TestAlertsHandler_AcknowledgeAlert_WrongMethod_405(t *testing.T) {
	t.Parallel()
	h := newAlertsHandler()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.AcknowledgeAlert(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("want 405, got %d", w.Code)
	}
}

func TestAlertsHandler_AcknowledgeAlert_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newAlertsHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.AcknowledgeAlert(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestAlertsHandler_AcknowledgeAlert_MissingAlertID_400(t *testing.T) {
	t.Parallel()
	h := newAlertsHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	h.AcknowledgeAlert(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "alert_id") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// ResolveAlert
// ---------------------------------------------------------------------------

func TestAlertsHandler_ResolveAlert_WrongMethod_405(t *testing.T) {
	t.Parallel()
	h := newAlertsHandler()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.ResolveAlert(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("want 405, got %d", w.Code)
	}
}

func TestAlertsHandler_ResolveAlert_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newAlertsHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.ResolveAlert(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestAlertsHandler_ResolveAlert_MissingAlertID_400(t *testing.T) {
	t.Parallel()
	h := newAlertsHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	h.ResolveAlert(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
