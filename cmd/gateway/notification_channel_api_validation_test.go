package main

// Coverage tests for notification_channel_api.go validation
// branches (Phase F-274).

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// notifChClaimsCtx -- mirrors auth_middleware bare-string key.
//
//nolint:staticcheck // SA1029: must match auth_middleware untyped key
func notifChClaimsCtx(parent context.Context) context.Context {
	return context.WithValue(parent, ctxKeyUserClaims, &JWTClaims{
		UserID: "test-user",
	})
}

// ---------------------------------------------------------------------------
// HandleSaveTelegramConfig
// ---------------------------------------------------------------------------

func TestHandleSaveTelegramConfig_NoClaims_401(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	g.HandleSaveTelegramConfig(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("want 401, got %d", w.Code)
	}
}

func TestHandleSaveTelegramConfig_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	req = req.WithContext(notifChClaimsCtx(req.Context()))
	w := httptest.NewRecorder()
	g.HandleSaveTelegramConfig(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleTestTelegram
// ---------------------------------------------------------------------------

func TestHandleTestTelegram_NoClaims_401(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleTestTelegram(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("want 401, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleValidateTelegramBot
// ---------------------------------------------------------------------------

func TestHandleValidateTelegramBot_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleValidateTelegramBot(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleValidateTelegramBot_MissingToken_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	g.HandleValidateTelegramBot(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleSaveWebhookConfig
// ---------------------------------------------------------------------------

func TestHandleSaveWebhookConfig_NoClaims_401(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	g.HandleSaveWebhookConfig(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("want 401, got %d", w.Code)
	}
}

func TestHandleSaveWebhookConfig_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	req = req.WithContext(notifChClaimsCtx(req.Context()))
	w := httptest.NewRecorder()
	g.HandleSaveWebhookConfig(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
