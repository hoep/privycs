package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// p4passapiNew builds a bare PasskeyAPI with nil gateway/passkeyService. This
// is only safe for branches that return before either field is dereferenced
// (missing auth claims, JSON decode errors, and the "no identification"
// validation branch), which is exactly what these tests exercise.
func p4passapiNew() *PasskeyAPI {
	return &PasskeyAPI{}
}

// TestP4PassApiBeginPasskeyRegistrationUnauthorized verifies the handler
// returns 401 when no authenticated user claims are present in the request
// context, before touching the passkey service.
func TestP4PassApiBeginPasskeyRegistrationUnauthorized(t *testing.T) {
	api := p4passapiNew()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/user/passkey/register/begin", nil)
	rec := httptest.NewRecorder()

	api.BeginPasskeyRegistration(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// TestP4PassApiListUserPasskeysUnauthorized verifies the handler returns 401
// when no authenticated user claims are present in the request context,
// before touching the passkey service.
func TestP4PassApiListUserPasskeysUnauthorized(t *testing.T) {
	api := p4passapiNew()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/user/passkey/list", nil)
	rec := httptest.NewRecorder()

	api.ListUserPasskeys(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// TestP4PassApiFinishPasskeyLoginInvalidJSON verifies a malformed JSON body
// yields a 400 before any service/gateway access.
func TestP4PassApiFinishPasskeyLoginInvalidJSON(t *testing.T) {
	api := p4passapiNew()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/passkey/login/finish", strings.NewReader("{not-json"))
	rec := httptest.NewRecorder()

	api.FinishPasskeyLogin(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// TestP4PassApiFinishPasskeyLoginUsernamelessSessionNotFound verifies a
// usernameless login finish with an unknown session_id yields a 401 without
// touching gateway/passkeyService (the challenge lookup is a package-level
// in-memory map).
func TestP4PassApiFinishPasskeyLoginUsernamelessSessionNotFound(t *testing.T) {
	api := p4passapiNew()
	body := `{"usernameless": true, "session_id": "definitely-not-a-real-session-id"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/passkey/login/finish", strings.NewReader(body))
	rec := httptest.NewRecorder()

	api.FinishPasskeyLogin(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// TestP4PassApiFinishPasskeyLoginMissingUserIdentification verifies the
// traditional (non-usernameless) flow returns 400 when neither user_id nor
// email is supplied, before touching gateway/passkeyService.
func TestP4PassApiFinishPasskeyLoginMissingUserIdentification(t *testing.T) {
	api := p4passapiNew()
	body := `{"session_id": "some-session"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/passkey/login/finish", strings.NewReader(body))
	rec := httptest.NewRecorder()

	api.FinishPasskeyLogin(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
}
