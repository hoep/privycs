package main

// Coverage tests for crowdsec_settings_api.go validation branches
// (Phase F-305).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func TestHandleUpdateCrowdSecSettings_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.handleUpdateCrowdSecSettings(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: ban_duration allow-list -- discrete UI dropdown
// values from the settings page. Anything else short-circuits
// before any DB write.
func TestHandleUpdateCrowdSecSettings_InvalidBanDuration_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"ban_duration":"99h","progressive_multiplier":2}`
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.handleUpdateCrowdSecSettings(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "ban_duration") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

// CONTRACT PIN: progressive_multiplier bounded [2, 4]. Lower would
// effectively disable progression; higher would explode ban times.
func TestHandleUpdateCrowdSecSettings_BadMultiplier_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"ban_duration":"1h","progressive_multiplier":10}`
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.handleUpdateCrowdSecSettings(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
