package main

// Coverage for cmd/gateway/passkey_api.go HTTP handlers:
//   BeginPasskeyRegistration, FinishPasskeyLogin, ListUserPasskeys.
//
// BeginPasskeyRegistration and ListUserPasskeys both call GetUserClaims(r)
// first; with no user claims set in the request context (as happens when
// the auth middleware never ran, e.g. hitting the handler directly in a
// unit test), they return 401 before ever touching api.passkeyService or
// api.gateway, so a zero-value *PasskeyAPI is sufficient.
//
// FinishPasskeyLogin parses the JSON body first (no claims check); an
// invalid body returns 400 before touching any service.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestP2PassApiBeginPasskeyRegistrationNoClaims verifies a 401 when the
// request has no user claims in its context.
func TestP2PassApiBeginPasskeyRegistrationNoClaims(t *testing.T) {
	api := &PasskeyAPI{}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/user/passkey/register/begin", nil)
	rec := httptest.NewRecorder()

	api.BeginPasskeyRegistration(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

// TestP2PassApiListUserPasskeysNoClaims verifies a 401 when the request has
// no user claims in its context.
func TestP2PassApiListUserPasskeysNoClaims(t *testing.T) {
	api := &PasskeyAPI{}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/user/passkey/list", nil)
	rec := httptest.NewRecorder()

	api.ListUserPasskeys(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

// TestP2PassApiFinishPasskeyLoginInvalidJSON verifies a 400 when the request
// body is not valid JSON, before any service/gateway field is touched.
func TestP2PassApiFinishPasskeyLoginInvalidJSON(t *testing.T) {
	api := &PasskeyAPI{}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/passkey/login/finish", bytes.NewBufferString("{not-json"))
	rec := httptest.NewRecorder()

	api.FinishPasskeyLogin(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

// TestP2PassApiFinishPasskeyLoginUsernamelessUnknownSession verifies that a
// well-formed usernameless request referencing a session ID that was never
// stored in usernamelessChallenges returns 401 (session expired/invalid),
// without touching api.passkeyService or api.gateway.
func TestP2PassApiFinishPasskeyLoginUsernamelessUnknownSession(t *testing.T) {
	api := &PasskeyAPI{}

	body := `{"usernameless": true, "session_id": "definitely-not-a-known-session-id-p2pass"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/passkey/login/finish", strings.NewReader(body))
	rec := httptest.NewRecorder()

	api.FinishPasskeyLogin(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}
