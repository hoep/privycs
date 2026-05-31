package main

// Coverage tests for global_dns_settings_api.go validation
// branches (Phase F-302).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleUpdateGlobalDNSSettings_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := &GlobalDNSSettingsAPIHandler{}
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.HandleUpdateGlobalDNSSettings(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
