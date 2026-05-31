package main

// Coverage tests for server_settings_api_handlers_post.go bad-JSON
// branches (Phase F-280).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newServerSettingsHandler() *ServerSettingsAPIHandler {
	return &ServerSettingsAPIHandler{}
}

func TestSaveSystemSettings_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newServerSettingsHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.SaveSystemSettings(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestSaveNetworkSettings_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newServerSettingsHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.SaveNetworkSettings(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestSaveSecuritySettings_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newServerSettingsHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.SaveSecuritySettings(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestSaveBackupSettings_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newServerSettingsHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.SaveBackupSettings(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestSaveAllSettings_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newServerSettingsHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.SaveAllSettings(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
