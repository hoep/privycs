package main

// Coverage tests for totp_api_challenges.go (TOTPChallenge, BackupCodeChallenge).
// Prefix: TestT12TOTP.
//
// Both handlers require api.gateway to type-assert to *Gateway before any DB
// access happens, so the cheap/reliable branches exercised here are: bad
// JSON, missing code, missing/invalid Authorization header, empty Bearer
// token, gateway-cast failure, and JWT-validation failure (using a bare
// *Gateway with nil authManager/jwtManager, which makes ValidateAuthToken
// fail fast with no DB or crypto setup needed).

import (
	"bytes"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// t12TOTPApi builds a TOTPApi whose getDB is never expected to be called by
// the branches under test (they all bail before hitting totpService).
func t12TOTPApi(gateway interface{}) *TOTPApi {
	return NewTOTPApi(func() *sql.DB { return nil }, gateway)
}

// ===========================================================================
// TOTPChallenge
// ===========================================================================

func TestT12TOTPChallenge_BadJSON_400(t *testing.T) {
	t.Parallel()
	api := t12TOTPApi(nil)
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	api.TOTPChallenge(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestT12TOTPChallenge_MissingCode_200False(t *testing.T) {
	t.Parallel()
	api := t12TOTPApi(nil)
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{"code":""}`))
	w := httptest.NewRecorder()
	api.TOTPChallenge(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"success":false`) {
		t.Errorf("expected success:false, got %s", w.Body.String())
	}
}

func TestT12TOTPChallenge_MissingAuthHeader_401(t *testing.T) {
	t.Parallel()
	api := t12TOTPApi(nil)
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{"code":"123456"}`))
	w := httptest.NewRecorder()
	api.TOTPChallenge(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestT12TOTPChallenge_EmptyBearerToken_401(t *testing.T) {
	t.Parallel()
	api := t12TOTPApi(nil)
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{"code":"123456"}`))
	req.Header.Set("Authorization", "Bearer ")
	w := httptest.NewRecorder()
	api.TOTPChallenge(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestT12TOTPChallenge_GatewayCastFail_500(t *testing.T) {
	t.Parallel()
	api := t12TOTPApi("not-a-gateway")
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{"code":"123456"}`))
	req.Header.Set("Authorization", "Bearer sometoken")
	w := httptest.NewRecorder()
	api.TOTPChallenge(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestT12TOTPChallenge_TokenValidationFail_401(t *testing.T) {
	t.Parallel()
	// Bare Gateway with nil authManager/jwtManager -> ValidateAuthToken
	// returns "invalid authentication token" with no DB/crypto needed.
	api := t12TOTPApi(&Gateway{})
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{"code":"123456"}`))
	req.Header.Set("Authorization", "Bearer sometoken")
	w := httptest.NewRecorder()
	api.TOTPChallenge(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d (%s)", w.Code, w.Body.String())
	}
}

// ===========================================================================
// BackupCodeChallenge
// ===========================================================================

func TestT12BackupCodeChallenge_BadJSON_400(t *testing.T) {
	t.Parallel()
	api := t12TOTPApi(nil)
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	api.BackupCodeChallenge(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestT12BackupCodeChallenge_MissingCode_200False(t *testing.T) {
	t.Parallel()
	api := t12TOTPApi(nil)
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{"code":""}`))
	w := httptest.NewRecorder()
	api.BackupCodeChallenge(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"success":false`) {
		t.Errorf("expected success:false, got %s", w.Body.String())
	}
}

func TestT12BackupCodeChallenge_MissingAuthHeader_401(t *testing.T) {
	t.Parallel()
	api := t12TOTPApi(nil)
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{"code":"11111111"}`))
	w := httptest.NewRecorder()
	api.BackupCodeChallenge(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestT12BackupCodeChallenge_EmptyBearerToken_401(t *testing.T) {
	t.Parallel()
	api := t12TOTPApi(nil)
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{"code":"11111111"}`))
	req.Header.Set("Authorization", "Bearer ")
	w := httptest.NewRecorder()
	api.BackupCodeChallenge(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestT12BackupCodeChallenge_GatewayCastFail_500(t *testing.T) {
	t.Parallel()
	api := t12TOTPApi(42)
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{"code":"11111111"}`))
	req.Header.Set("Authorization", "Bearer sometoken")
	w := httptest.NewRecorder()
	api.BackupCodeChallenge(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestT12BackupCodeChallenge_TokenValidationFail_401(t *testing.T) {
	t.Parallel()
	api := t12TOTPApi(&Gateway{})
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{"code":"11111111"}`))
	req.Header.Set("Authorization", "Bearer sometoken")
	w := httptest.NewRecorder()
	api.BackupCodeChallenge(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d (%s)", w.Code, w.Body.String())
	}
}
