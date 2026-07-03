package main

// Coverage for cmd/gateway/email_api.go HTTP handlers:
//   DeleteSMTPConfigurationHandler, TestSMTPConfigurationHandler,
//   SendEmailFromTemplateHandler, GetEmailConfigHandler.
//
// All four call g.validateEmailAdminAuth(r) first, which in turn calls
// g.validateJWTFromRequest(r). With no Authorization header and no
// "auth-token" cookie on the request, validateJWTFromRequest returns a
// plain (non-*AuthError) error BEFORE touching g.jwtManager or any
// business-logic/DB layer, so writeAuthError falls through to its generic
// 401 Unauthorized branch. This lets us exercise the auth-guard branch of
// every handler with a zero-value *Gateway (no dbManager, no emailService).

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// TestP2EmaiApiDeleteSMTPConfigurationHandlerNoAuth verifies a 401 when the
// request carries no authentication.
func TestP2EmaiApiDeleteSMTPConfigurationHandlerNoAuth(t *testing.T) {
	g := &Gateway{}

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/email/smtp/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.DeleteSMTPConfigurationHandler(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

// TestP2EmaiApiTestSMTPConfigurationHandlerNoAuth verifies a 401 when the
// request carries no authentication.
func TestP2EmaiApiTestSMTPConfigurationHandlerNoAuth(t *testing.T) {
	g := &Gateway{}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/email/smtp/1/test", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.TestSMTPConfigurationHandler(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

// TestP2EmaiApiSendEmailFromTemplateHandlerNoAuth verifies a 401 when the
// request carries no authentication (before the JSON body is even parsed).
func TestP2EmaiApiSendEmailFromTemplateHandlerNoAuth(t *testing.T) {
	g := &Gateway{}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/email/send-template", nil)
	rec := httptest.NewRecorder()

	g.SendEmailFromTemplateHandler(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

// TestP2EmaiApiGetEmailConfigHandlerNoAuth verifies a 401 when the request
// carries no authentication.
func TestP2EmaiApiGetEmailConfigHandlerNoAuth(t *testing.T) {
	g := &Gateway{}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/email/config", nil)
	rec := httptest.NewRecorder()

	g.GetEmailConfigHandler(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}
