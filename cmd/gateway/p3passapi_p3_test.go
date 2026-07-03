package main

// Coverage for cmd/gateway/passkey_api.go
// Prefix: P3PassApi
//
// Only the branches that return before touching api.passkeyService /
// api.gateway are exercised here, so a zero-value *PasskeyAPI is a safe
// receiver: missing auth claims, invalid JSON body, and in-memory
// usernameless-challenge lookups that don't require the WebAuthn service.

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func p3passapiNewAPI() *PasskeyAPI {
	return &PasskeyAPI{}
}

func TestP3PassApiBeginPasskeyRegistrationNoClaims(t *testing.T) {
	api := p3passapiNewAPI()

	req := httptest.NewRequest("POST", "/api/v1/user/passkey/register/begin", nil)
	rec := httptest.NewRecorder()

	api.BeginPasskeyRegistration(rec, req)

	if rec.Code != 401 {
		t.Fatalf("expected 401 for missing claims, got %d", rec.Code)
	}
}

func TestP3PassApiFinishPasskeyLoginInvalidJSON(t *testing.T) {
	api := p3passapiNewAPI()

	req := httptest.NewRequest("POST", "/api/v1/auth/passkey/login/finish", bytes.NewBufferString("{not-json"))
	rec := httptest.NewRecorder()

	api.FinishPasskeyLogin(rec, req)

	if rec.Code != 400 {
		t.Fatalf("expected 400 for invalid JSON body, got %d", rec.Code)
	}
}

func TestP3PassApiFinishPasskeyLoginUsernamelessUnknownSession(t *testing.T) {
	api := p3passapiNewAPI()

	body, _ := json.Marshal(map[string]interface{}{
		"usernameless": true,
		"session_id":   "p3passapi-unknown-session-id",
	})
	req := httptest.NewRequest("POST", "/api/v1/auth/passkey/login/finish", bytes.NewBuffer(body))
	rec := httptest.NewRecorder()

	api.FinishPasskeyLogin(rec, req)

	if rec.Code != 401 {
		t.Fatalf("expected 401 for unknown usernameless session, got %d", rec.Code)
	}
}

func TestP3PassApiFinishPasskeyLoginMissingUserIdentification(t *testing.T) {
	api := p3passapiNewAPI()

	body, _ := json.Marshal(map[string]interface{}{
		"session_id": "some-session",
	})
	req := httptest.NewRequest("POST", "/api/v1/auth/passkey/login/finish", bytes.NewBuffer(body))
	rec := httptest.NewRecorder()

	api.FinishPasskeyLogin(rec, req)

	if rec.Code != 400 {
		t.Fatalf("expected 400 for missing user_id/email, got %d", rec.Code)
	}
}

func TestP3PassApiFinishPasskeyLoginMissingSessionID(t *testing.T) {
	api := p3passapiNewAPI()

	body, _ := json.Marshal(map[string]interface{}{
		"user_id": "user-123",
	})
	req := httptest.NewRequest("POST", "/api/v1/auth/passkey/login/finish", bytes.NewBuffer(body))
	rec := httptest.NewRecorder()

	api.FinishPasskeyLogin(rec, req)

	if rec.Code != 400 {
		t.Fatalf("expected 400 for missing session_id, got %d", rec.Code)
	}
}

func TestP3PassApiListUserPasskeysNoClaims(t *testing.T) {
	api := p3passapiNewAPI()

	req := httptest.NewRequest("GET", "/api/v1/user/passkey/list", nil)
	rec := httptest.NewRecorder()

	api.ListUserPasskeys(rec, req)

	if rec.Code != 401 {
		t.Fatalf("expected 401 for missing claims, got %d", rec.Code)
	}
}
