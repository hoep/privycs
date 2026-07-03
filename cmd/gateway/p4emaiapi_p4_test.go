package main

// Coverage for cmd/gateway/email_api.go HTTP handlers:
//   DeleteSMTPConfigurationHandler, TestSMTPConfigurationHandler,
//   SendEmailFromTemplateHandler, GetEmailConfigHandler.
// Prefix: P4EmaiApi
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

func TestP4EmaiApiDeleteSMTPConfigurationHandlerNoAuth(t *testing.T) {
	g := &Gateway{}

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/email/smtp/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.DeleteSMTPConfigurationHandler(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestP4EmaiApiTestSMTPConfigurationHandlerNoAuth(t *testing.T) {
	g := &Gateway{}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/email/smtp/1/test", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.TestSMTPConfigurationHandler(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestP4EmaiApiSendEmailFromTemplateHandlerNoAuth(t *testing.T) {
	g := &Gateway{}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/email/send-template", nil)
	rec := httptest.NewRecorder()

	g.SendEmailFromTemplateHandler(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestP4EmaiApiGetEmailConfigHandlerNoAuth(t *testing.T) {
	g := &Gateway{}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/email/config", nil)
	rec := httptest.NewRecorder()

	g.GetEmailConfigHandler(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

// A cookie whose value is not a valid JWT hits the exact same
// "no valid authentication token found" / token-validation-failure path as
// no-Authorization-header, just via the cookie branch of
// validateJWTFromRequest. This exercises a second entry point into the same
// 401 guard without needing a real signed token.
func TestP4EmaiApiDeleteSMTPConfigurationHandlerInvalidCookie(t *testing.T) {
	g := &Gateway{}

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/email/smtp/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req.AddCookie(&http.Cookie{Name: "auth-token", Value: "not-a-real-jwt"})
	rec := httptest.NewRecorder()

	g.DeleteSMTPConfigurationHandler(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}
