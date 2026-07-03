package main

// Coverage tests for email_api.go (Phase P1 batch).
//
// Covered HTTP handlers: DeleteSMTPConfigurationHandler,
// TestSMTPConfigurationHandler, SendTestEmailHandler,
// SendEmailFromTemplateHandler, GetEmailConfigHandler,
// TestEmailConfigHandler.
//
// Every one of these calls g.validateEmailAdminAuth(r) as its very first
// step. With no Authorization header and no auth-token cookie on the
// request, validateJWTFromRequest fails before touching the DB, JWT
// manager, or email service, so a zero-value *Gateway is sufficient to
// drive the documented 401 branch for all six handlers.

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestP1EmaiApi_DeleteSMTPConfigurationHandler_Unauthorized(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	w := httptest.NewRecorder()
	g.DeleteSMTPConfigurationHandler(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("want 401, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestP1EmaiApi_TestSMTPConfigurationHandler_Unauthorized(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	w := httptest.NewRecorder()
	g.TestSMTPConfigurationHandler(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("want 401, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestP1EmaiApi_SendTestEmailHandler_Unauthorized(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	w := httptest.NewRecorder()
	g.SendTestEmailHandler(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("want 401, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestP1EmaiApi_SendEmailFromTemplateHandler_Unauthorized(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	w := httptest.NewRecorder()
	g.SendEmailFromTemplateHandler(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("want 401, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestP1EmaiApi_GetEmailConfigHandler_Unauthorized(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.GetEmailConfigHandler(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("want 401, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestP1EmaiApi_TestEmailConfigHandler_Unauthorized(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	w := httptest.NewRecorder()
	g.TestEmailConfigHandler(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("want 401, got %d (body=%s)", w.Code, w.Body.String())
	}
}
