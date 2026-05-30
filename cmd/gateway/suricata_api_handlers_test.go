package main

// Coverage tests for suricata_api_query_handlers + service_handlers
// (Phase F-227).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

// CONTRACT PIN: missing user_claims context -> 401. This is the
// auth-guard at the handler level (in case middleware drops the
// claim somehow). Pin no-panic on the cold path.
func TestHandleGetAlerts_NoUserClaims_401(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleGetAlerts(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("want 401, got %d", w.Code)
	}
}

func TestHandleGetStatistics_NoUserClaims_401(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleGetStatistics(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("want 401, got %d", w.Code)
	}
}

// HandleGetAlertStatistics has stricter validation up-front so it
// returns 400 on the empty query before reaching the auth guard.
func TestHandleGetAlertStatistics_EmptyQuery_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleGetAlertStatistics(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleServiceControl_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleServiceControl(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleUpdateConfig_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleUpdateConfig(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
