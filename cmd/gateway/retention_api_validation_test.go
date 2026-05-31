package main

// Coverage tests for retention_api.go validation branches
// (Phase F-285).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newRetentionHandler() *RetentionPolicyAPIHandler {
	return &RetentionPolicyAPIHandler{}
}

func TestHandleUpdateRetentionPolicy_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newRetentionHandler()
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.HandleUpdateRetentionPolicy(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleUpdateRetentionPolicy_ZeroRetentionDays_400(t *testing.T) {
	t.Parallel()
	h := newRetentionHandler()
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	h.HandleUpdateRetentionPolicy(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: aggregation_tier allow-list -- raw / 1min / 5min /
// hourly / daily / weekly / monthly. Mirrors the partition naming
// scheme in the timescale hypertables.
func TestHandleUpdateRetentionPolicy_InvalidTier_400(t *testing.T) {
	t.Parallel()
	h := newRetentionHandler()
	body := `{"retention_days":7,"aggregation_tier":"telepathy"}`
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	h.HandleUpdateRetentionPolicy(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "aggregation_tier") {
		t.Errorf("wording: %s", w.Body.String())
	}
}
