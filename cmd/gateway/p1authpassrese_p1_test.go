package main

// Coverage for cmd/gateway/auth_password_reset.go
// Prefix: P1AuthPassRese

import (
	"bytes"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestP1AuthPassReseGenerateResetTokenIsHex64(t *testing.T) {
	token, err := generateResetToken()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(token) != 64 {
		t.Errorf("expected 64 hex chars (32 bytes), got %d: %q", len(token), token)
	}
	if _, err := hex.DecodeString(token); err != nil {
		t.Errorf("expected valid hex token, got error: %v", err)
	}

	// Two calls should not collide.
	token2, err := generateResetToken()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if token == token2 {
		t.Error("expected two independently generated tokens to differ")
	}
}

func TestP1AuthPassReseAuthServiceNilGateway(t *testing.T) {
	ae := &AuthEndpoints{}
	if svc := ae.authService(); svc != nil {
		t.Errorf("expected nil AuthService when gateway is nil, got %v", svc)
	}
}

func TestP1AuthPassReseAuthServiceNilAuthManager(t *testing.T) {
	ae := &AuthEndpoints{gateway: &Gateway{}}
	if svc := ae.authService(); svc != nil {
		t.Errorf("expected nil AuthService when authManager is nil, got %v", svc)
	}
}

func TestP1AuthPassReseSendPasswordResetEmailNoEmailService(t *testing.T) {
	ae := &AuthEndpoints{gateway: &Gateway{}}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/forgot-password", nil)

	err := ae.sendPasswordResetEmail(req, "user@example.com", "https://app.example.com/reset-password?token=abc")
	if err == nil {
		t.Fatal("expected error when email service is not configured")
	}
	if !strings.Contains(err.Error(), "email service not configured") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestP1AuthPassReseHandleForgotPasswordWrongMethod(t *testing.T) {
	ae := &AuthEndpoints{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/forgot-password", nil)
	rec := httptest.NewRecorder()

	ae.HandleForgotPassword(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected 405, got %d", rec.Code)
	}
}

func TestP1AuthPassReseHandleForgotPasswordInvalidJSON(t *testing.T) {
	ae := &AuthEndpoints{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/forgot-password", bytes.NewBufferString("not-json"))
	rec := httptest.NewRecorder()

	ae.HandleForgotPassword(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for invalid JSON, got %d", rec.Code)
	}
}

func TestP1AuthPassReseHandleForgotPasswordEmptyEmail(t *testing.T) {
	ae := &AuthEndpoints{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/forgot-password", bytes.NewBufferString(`{"email":"   "}`))
	rec := httptest.NewRecorder()

	ae.HandleForgotPassword(rec, req)

	// Always returns the generic 200 message regardless of whether the
	// account exists, to avoid user enumeration.
	if rec.Code != http.StatusOK {
		t.Errorf("expected 200 generic response for empty email, got %d", rec.Code)
	}
}

func TestP1AuthPassReseHandleForgotPasswordDBErrorStillGeneric(t *testing.T) {
	ae := &AuthEndpoints{gateway: &Gateway{dbManager: newSQLMockDBManager(t)}}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/forgot-password", bytes.NewBufferString(`{"email":"user@example.com"}`))
	rec := httptest.NewRecorder()

	ae.HandleForgotPassword(rec, req)

	// Even when the token-store DB call fails, the handler still responds
	// with the generic success message (no enumeration).
	if rec.Code != http.StatusOK {
		t.Errorf("expected 200 generic response even on DB error, got %d", rec.Code)
	}
}

func TestP1AuthPassReseHandleResetPasswordWrongMethod(t *testing.T) {
	ae := &AuthEndpoints{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/reset-password", nil)
	rec := httptest.NewRecorder()

	ae.HandleResetPassword(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected 405, got %d", rec.Code)
	}
}

func TestP1AuthPassReseHandleResetPasswordInvalidJSON(t *testing.T) {
	ae := &AuthEndpoints{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/reset-password", bytes.NewBufferString("not-json"))
	rec := httptest.NewRecorder()

	ae.HandleResetPassword(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for invalid JSON, got %d", rec.Code)
	}
}

func TestP1AuthPassReseHandleResetPasswordMissingFields(t *testing.T) {
	ae := &AuthEndpoints{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/reset-password", bytes.NewBufferString(`{"token":"","new_password":""}`))
	rec := httptest.NewRecorder()

	ae.HandleResetPassword(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for missing token/password, got %d", rec.Code)
	}
}

func TestP1AuthPassReseHandleResetPasswordWeakPassword(t *testing.T) {
	ae := &AuthEndpoints{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/reset-password", bytes.NewBufferString(`{"token":"sometoken","new_password":"weak"}`))
	rec := httptest.NewRecorder()

	ae.HandleResetPassword(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for weak password, got %d", rec.Code)
	}
}

func TestP1AuthPassReseHandleResetPasswordInvalidToken(t *testing.T) {
	ae := &AuthEndpoints{gateway: &Gateway{dbManager: newSQLMockDBManager(t)}}
	body := `{"token":"sometoken","new_password":"MyStr0ng!Passw0rd"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/reset-password", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()

	ae.HandleResetPassword(rec, req)

	// The token lookup fails against the unmocked sqlmock DB -> treated as
	// an invalid/expired token.
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for invalid/expired token, got %d", rec.Code)
	}
}
