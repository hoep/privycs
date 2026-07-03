package main

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
)

// --- respondJSON ---

func TestP2SecuRotaApiRespondJSON_WritesBody(t *testing.T) {
	api := &SecurityRotationAPI{}
	rec := httptest.NewRecorder()

	api.respondJSON(rec, map[string]interface{}{"ok": true})

	if rec.Body.Len() == 0 {
		t.Errorf("expected non-empty JSON body written")
	}
	if !strings.Contains(rec.Body.String(), "ok") {
		t.Errorf("expected body to contain 'ok', got %q", rec.Body.String())
	}
}

// --- RotateDatabasePassword ---

func TestP2SecuRotaApiRotateDatabasePassword_Unauthorized(t *testing.T) {
	api := &SecurityRotationAPI{}
	req := httptest.NewRequest("POST", "/api/v1/security/rotate/db-password", nil)
	rec := httptest.NewRecorder()

	api.RotateDatabasePassword(rec, req)

	if rec.Code != 401 {
		t.Errorf("expected 401 without user claims, got %d", rec.Code)
	}
}

func TestP2SecuRotaApiRotateDatabasePassword_InvalidBody(t *testing.T) {
	api := &SecurityRotationAPI{}
	req := httptest.NewRequest("POST", "/api/v1/security/rotate/db-password", strings.NewReader("{not json"))
	ctx := context.WithValue(req.Context(), ctxKeyUserClaims, &JWTClaims{UserID: "u1"})
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()

	api.RotateDatabasePassword(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid JSON body, got %d", rec.Code)
	}
}

func TestP2SecuRotaApiRotateDatabasePassword_MissingRequiredFields(t *testing.T) {
	api := &SecurityRotationAPI{}
	req := httptest.NewRequest("POST", "/api/v1/security/rotate/db-password", strings.NewReader(`{}`))
	ctx := context.WithValue(req.Context(), ctxKeyUserClaims, &JWTClaims{UserID: "u1"})
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()

	api.RotateDatabasePassword(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for missing new_password/username, got %d", rec.Code)
	}
}

// --- RotateJWTSecret ---

func TestP2SecuRotaApiRotateJWTSecret_Unauthorized(t *testing.T) {
	api := &SecurityRotationAPI{}
	req := httptest.NewRequest("POST", "/api/v1/security/rotate/jwt-secret", nil)
	rec := httptest.NewRecorder()

	api.RotateJWTSecret(rec, req)

	if rec.Code != 401 {
		t.Errorf("expected 401 without user claims, got %d", rec.Code)
	}
}

func TestP2SecuRotaApiRotateJWTSecret_InvalidBody(t *testing.T) {
	api := &SecurityRotationAPI{}
	req := httptest.NewRequest("POST", "/api/v1/security/rotate/jwt-secret", strings.NewReader("{not json"))
	ctx := context.WithValue(req.Context(), ctxKeyUserClaims, &JWTClaims{UserID: "u1"})
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()

	api.RotateJWTSecret(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid JSON body, got %d", rec.Code)
	}
}

func TestP2SecuRotaApiRotateJWTSecret_MissingNewSecret(t *testing.T) {
	api := &SecurityRotationAPI{}
	req := httptest.NewRequest("POST", "/api/v1/security/rotate/jwt-secret", strings.NewReader(`{}`))
	ctx := context.WithValue(req.Context(), ctxKeyUserClaims, &JWTClaims{UserID: "u1"})
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()

	api.RotateJWTSecret(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for missing new_secret, got %d", rec.Code)
	}
}

// --- GeneratePassword ---

func TestP2SecuRotaApiGeneratePassword_Unauthorized(t *testing.T) {
	api := &SecurityRotationAPI{}
	req := httptest.NewRequest("POST", "/api/v1/security/generate-password", nil)
	rec := httptest.NewRecorder()

	api.GeneratePassword(rec, req)

	if rec.Code != 401 {
		t.Errorf("expected 401 without user claims, got %d", rec.Code)
	}
}

func TestP2SecuRotaApiGeneratePassword_Authorized(t *testing.T) {
	api := &SecurityRotationAPI{}
	req := httptest.NewRequest("POST", "/api/v1/security/generate-password", strings.NewReader(`{"length":20}`))
	ctx := context.WithValue(req.Context(), ctxKeyUserClaims, &JWTClaims{UserID: "u1"})
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()

	api.GeneratePassword(rec, req)

	if rec.Code != 200 {
		t.Errorf("expected 200 for authorized password generation, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "password") {
		t.Errorf("expected body to contain generated password field, got %q", rec.Body.String())
	}
}
