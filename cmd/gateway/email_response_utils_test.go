package main

// Tests for email_response_utils.go. All 15 funcs were 0%%.
// Pure helpers: HTTP response writers + SMTP password redaction +
// DTO constructors. No DB required.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// ============================================================================
// writeJSONResponse + thin status-code wrappers
// ============================================================================

func TestWriteJSONResponse_Happy(t *testing.T) {
	t.Parallel()
	w := httptest.NewRecorder()
	writeJSONResponse(w, http.StatusTeapot, map[string]string{"k": "v"})
	if w.Code != http.StatusTeapot {
		t.Errorf("code = %d", w.Code)
	}
	if w.Header().Get("Content-Type") != "application/json" {
		t.Errorf("Content-Type = %q", w.Header().Get("Content-Type"))
	}
	var got map[string]string
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got["k"] != "v" {
		t.Errorf("body = %+v", got)
	}
}

func TestWriteSuccessResponse(t *testing.T) {
	t.Parallel()
	w := httptest.NewRecorder()
	writeSuccessResponse(w, "ok")
	if w.Code != http.StatusOK {
		t.Errorf("code = %d want 200", w.Code)
	}
}

func TestWriteCreatedResponse(t *testing.T) {
	t.Parallel()
	w := httptest.NewRecorder()
	writeCreatedResponse(w, "created")
	if w.Code != http.StatusCreated {
		t.Errorf("code = %d want 201", w.Code)
	}
}

func TestWriteErrorResponse(t *testing.T) {
	t.Parallel()
	w := httptest.NewRecorder()
	writeErrorResponse(w, http.StatusForbidden, "no")
	if w.Code != http.StatusForbidden {
		t.Errorf("code = %d", w.Code)
	}
	var got APIResponse
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Success || got.Message != "no" {
		t.Errorf("got = %+v", got)
	}
}

func TestWriteBadRequestResponse(t *testing.T) {
	t.Parallel()
	w := httptest.NewRecorder()
	writeBadRequestResponse(w, "bad")
	if w.Code != http.StatusBadRequest {
		t.Errorf("code = %d", w.Code)
	}
}

func TestWriteNotFoundResponse(t *testing.T) {
	t.Parallel()
	w := httptest.NewRecorder()
	writeNotFoundResponse(w, "missing")
	if w.Code != http.StatusNotFound {
		t.Errorf("code = %d", w.Code)
	}
}

func TestWriteInternalErrorResponse(t *testing.T) {
	t.Parallel()
	w := httptest.NewRecorder()
	writeInternalErrorResponse(w, "boom")
	if w.Code != http.StatusInternalServerError {
		t.Errorf("code = %d", w.Code)
	}
}

func TestWriteConflictResponse(t *testing.T) {
	t.Parallel()
	w := httptest.NewRecorder()
	writeConflictResponse(w, "conflict")
	if w.Code != http.StatusConflict {
		t.Errorf("code = %d", w.Code)
	}
}

// ============================================================================
// SMTP password redaction (critical security pin)
// ============================================================================

func TestRemoveSMTPPasswordFromResponse_NilSafe(t *testing.T) {
	t.Parallel()
	// Must not panic on nil.
	removeSMTPPasswordFromResponse(nil)
}

func TestRemoveSMTPPasswordFromResponse_Redacts(t *testing.T) {
	t.Parallel()
	cfg := &SMTPConfiguration{
		Name: "main", SMTPHost: "smtp.example.com", Password: "secret123",
	}
	removeSMTPPasswordFromResponse(cfg)
	if cfg.Password != "" {
		t.Errorf("Password should be empty after redaction, got %q", cfg.Password)
	}
	// Other fields preserved.
	if cfg.Name != "main" || cfg.SMTPHost != "smtp.example.com" {
		t.Errorf("non-password fields mutated: %+v", cfg)
	}
}

func TestRemoveSMTPPasswordsFromResponse_BatchRedacts(t *testing.T) {
	t.Parallel()
	cfgs := []*SMTPConfiguration{
		{Name: "a", Password: "p1"},
		{Name: "b", Password: "p2"},
		nil, // nil-safe iteration
	}
	removeSMTPPasswordsFromResponse(cfgs)
	for i, cfg := range cfgs {
		if cfg == nil {
			continue
		}
		if cfg.Password != "" {
			t.Errorf("cfg[%d].Password = %q", i, cfg.Password)
		}
	}
}

// ============================================================================
// SMTP config response builders -- verify password is redacted in returned DTO
// ============================================================================

func TestCreateSMTPConfigResponse_RedactsConfigPassword(t *testing.T) {
	t.Parallel()
	cfg := &SMTPConfiguration{Name: "test", Password: "secret"}
	resp := createSMTPConfigResponse(true, nil, cfg, "ok")
	if resp.Configuration.Password != "" {
		t.Errorf("password leaked: %+v", resp)
	}
	if !resp.Success || resp.Message != "ok" {
		t.Errorf("response fields: %+v", resp)
	}
}

func TestCreateSMTPConfigResponse_RedactsConfigsList(t *testing.T) {
	t.Parallel()
	cfgs := []*SMTPConfiguration{
		{Name: "a", Password: "p1"},
		{Name: "b", Password: "p2"},
	}
	resp := createSMTPConfigResponse(true, cfgs, nil, "")
	for _, c := range resp.Configurations {
		if c.Password != "" {
			t.Errorf("password leaked in list: %+v", c)
		}
	}
}

func TestCreateSMTPConfigResponse_NilArgsNoPanic(t *testing.T) {
	t.Parallel()
	// Both nil -- response should be constructed without panic.
	resp := createSMTPConfigResponse(false, nil, nil, "no config")
	if resp.Success || resp.Message != "no config" {
		t.Errorf("response: %+v", resp)
	}
}

// ============================================================================
// Email-send DTO + frontend config DTOs
// ============================================================================

func TestCreateEmailSendResponse(t *testing.T) {
	t.Parallel()
	email := &EmailQueueItem{ID: "e1", ToEmail: "a@x"}
	resp := createEmailSendResponse(true, "queued", email, "")
	if !resp.Success || resp.Message != "queued" || resp.Email != email {
		t.Errorf("got = %+v", resp)
	}
	// Error path
	resp2 := createEmailSendResponse(false, "failed", nil, "boom")
	if resp2.Success || resp2.Error != "boom" {
		t.Errorf("got = %+v", resp2)
	}
}

func TestCreateFrontendConfigResponse(t *testing.T) {
	t.Parallel()
	cfg := map[string]interface{}{"enabled": true, "host": "smtp.example.com"}
	resp := createFrontendConfigResponse(cfg)
	if !resp.Success {
		t.Error("Success should be true")
	}
	if resp.Config["host"] != "smtp.example.com" {
		t.Errorf("config not passed through: %+v", resp.Config)
	}
}

func TestCreateDefaultFrontendConfig(t *testing.T) {
	t.Parallel()
	cfg := createDefaultFrontendConfig()
	// Verify all expected keys present + the documented defaults.
	wantKeys := []string{"enabled", "host", "port", "username", "password", "encryption", "fromEmail", "fromName"}
	for _, k := range wantKeys {
		if _, ok := cfg[k]; !ok {
			t.Errorf("missing key %q", k)
		}
	}
	if cfg["enabled"] != false {
		t.Errorf("enabled default = %v want false", cfg["enabled"])
	}
	if cfg["port"] != 587 {
		t.Errorf("port default = %v want 587", cfg["port"])
	}
	if cfg["encryption"] != "TLS" {
		t.Errorf("encryption default = %q", cfg["encryption"])
	}
	if cfg["fromName"] != "Privycs System" {
		t.Errorf("fromName default = %q", cfg["fromName"])
	}
}

func TestCreateFrontendConfigFromSMTP(t *testing.T) {
	t.Parallel()
	smtp := &SMTPConfiguration{
		Enabled: true, SMTPHost: "smtp.example.com", SMTPPort: 465,
		Username: "alice", Password: "leak-me-pls", SecurityType: "ssl",
		FromEmail: "from@x", FromName: "Privycs",
	}
	cfg := createFrontendConfigFromSMTP(smtp)
	if cfg["host"] != "smtp.example.com" || cfg["port"] != 465 {
		t.Errorf("host/port: %+v", cfg)
	}
	// CRITICAL security pin: password MUST be empty in the frontend response.
	if cfg["password"] != "" {
		t.Errorf("password LEAKED to frontend: %v", cfg["password"])
	}
	// SecurityType should be converted via convertSecurityTypeToFrontend.
	if cfg["encryption"] == nil {
		t.Error("encryption missing")
	}
}
