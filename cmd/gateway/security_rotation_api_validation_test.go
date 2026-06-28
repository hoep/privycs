package main

// Coverage tests for security_rotation_api_handlers.go validation
// branches (Phase F-279).

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newSecRotationAPI() *SecurityRotationAPI {
	return &SecurityRotationAPI{}
}

// secRotClaimsCtx -- mirrors auth_middleware bare-string key.
//
//nolint:staticcheck // SA1029: must match auth_middleware untyped key
func secRotClaimsCtx(parent context.Context) context.Context {
	return context.WithValue(parent, ctxKeyUserClaims, &JWTClaims{
		UserID: "test-user",
	})
}

// ---------------------------------------------------------------------------
// RotateDatabasePassword
// ---------------------------------------------------------------------------

func TestRotateDatabasePassword_NoClaims_401(t *testing.T) {
	t.Parallel()
	api := newSecRotationAPI()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	api.RotateDatabasePassword(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("want 401, got %d", w.Code)
	}
}

func TestRotateDatabasePassword_BadJSON_400(t *testing.T) {
	t.Parallel()
	api := newSecRotationAPI()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	req = req.WithContext(secRotClaimsCtx(req.Context()))
	w := httptest.NewRecorder()
	api.RotateDatabasePassword(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestRotateDatabasePassword_MissingFields_400(t *testing.T) {
	t.Parallel()
	api := newSecRotationAPI()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	req = req.WithContext(secRotClaimsCtx(req.Context()))
	w := httptest.NewRecorder()
	api.RotateDatabasePassword(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "new_password") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// RotateJWTSecret
// ---------------------------------------------------------------------------

func TestRotateJWTSecret_NoClaims_401(t *testing.T) {
	t.Parallel()
	api := newSecRotationAPI()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	api.RotateJWTSecret(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("want 401, got %d", w.Code)
	}
}

func TestRotateJWTSecret_BadJSON_400(t *testing.T) {
	t.Parallel()
	api := newSecRotationAPI()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	req = req.WithContext(secRotClaimsCtx(req.Context()))
	w := httptest.NewRecorder()
	api.RotateJWTSecret(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestRotateJWTSecret_MissingNewSecret_400(t *testing.T) {
	t.Parallel()
	api := newSecRotationAPI()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	req = req.WithContext(secRotClaimsCtx(req.Context()))
	w := httptest.NewRecorder()
	api.RotateJWTSecret(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// ValidatePassword
// ---------------------------------------------------------------------------

func TestValidatePassword_NoClaims_401(t *testing.T) {
	t.Parallel()
	api := newSecRotationAPI()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	api.ValidatePassword(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("want 401, got %d", w.Code)
	}
}

func TestValidatePassword_BadJSON_400(t *testing.T) {
	t.Parallel()
	api := newSecRotationAPI()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	req = req.WithContext(secRotClaimsCtx(req.Context()))
	w := httptest.NewRecorder()
	api.ValidatePassword(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
