package main

// Coverage tests for killswitch_api.go input-validation branches
// that return BEFORE the gateway/DB call (Phase F-252).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func newKillSwitchHandler() *KillSwitchHandler {
	return &KillSwitchHandler{}
}

// ---------------------------------------------------------------------------
// HandleEnableKillSwitch
// ---------------------------------------------------------------------------

func TestHandleEnableKillSwitch_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newKillSwitchHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.HandleEnableKillSwitch(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleEnableKillSwitch_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	h := newKillSwitchHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	h.HandleEnableKillSwitch(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "agent_id") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleDisableKillSwitch
// ---------------------------------------------------------------------------

func TestHandleDisableKillSwitch_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newKillSwitchHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.HandleDisableKillSwitch(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleDisableKillSwitch_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	h := newKillSwitchHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	h.HandleDisableKillSwitch(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleGetKillSwitchStatus
// ---------------------------------------------------------------------------

func TestHandleGetKillSwitchStatus_MissingUserID_400(t *testing.T) {
	t.Parallel()
	h := newKillSwitchHandler()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"user_id": ""})
	w := httptest.NewRecorder()
	h.HandleGetKillSwitchStatus(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleToggleKillSwitch
// ---------------------------------------------------------------------------

func TestHandleToggleKillSwitch_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newKillSwitchHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.HandleToggleKillSwitch(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleToggleKillSwitch_MissingUserID_400(t *testing.T) {
	t.Parallel()
	h := newKillSwitchHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	h.HandleToggleKillSwitch(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "user_id") {
		t.Errorf("wording: %s", w.Body.String())
	}
}
