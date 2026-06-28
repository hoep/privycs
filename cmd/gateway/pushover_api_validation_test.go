package main

// Coverage tests for pushover_api_handlers.go validation branches
// (Phase F-277).

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newPushoverAPI() *PushoverAPI {
	return &PushoverAPI{}
}

// pushoverClaimsCtx -- mirrors auth_middleware bare-string key.
//
//nolint:staticcheck // SA1029: must match auth_middleware untyped key
func pushoverClaimsCtx(parent context.Context) context.Context {
	return context.WithValue(parent, ctxKeyUserClaims, &JWTClaims{
		UserID: "test-user",
	})
}

// ---------------------------------------------------------------------------
// SavePushoverConfig
// ---------------------------------------------------------------------------

func TestSavePushoverConfig_NoClaims_401(t *testing.T) {
	t.Parallel()
	api := newPushoverAPI()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	api.SavePushoverConfig(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("want 401, got %d", w.Code)
	}
}

func TestSavePushoverConfig_BadJSON_400(t *testing.T) {
	t.Parallel()
	api := newPushoverAPI()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	req = req.WithContext(pushoverClaimsCtx(req.Context()))
	w := httptest.NewRecorder()
	api.SavePushoverConfig(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// ValidatePushoverCredentials
// ---------------------------------------------------------------------------

func TestValidatePushoverCredentials_NoClaims_401(t *testing.T) {
	t.Parallel()
	api := newPushoverAPI()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	api.ValidatePushoverCredentials(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("want 401, got %d", w.Code)
	}
}

func TestValidatePushoverCredentials_BadJSON_400(t *testing.T) {
	t.Parallel()
	api := newPushoverAPI()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	req = req.WithContext(pushoverClaimsCtx(req.Context()))
	w := httptest.NewRecorder()
	api.ValidatePushoverCredentials(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// SendTestNotification
// ---------------------------------------------------------------------------

func TestSendTestNotification_NoClaims_401(t *testing.T) {
	t.Parallel()
	api := newPushoverAPI()
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	w := httptest.NewRecorder()
	api.SendTestNotification(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("want 401, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// SaveEmailNotificationSettings
// ---------------------------------------------------------------------------

func TestSaveEmailNotificationSettings_NoClaims_401(t *testing.T) {
	t.Parallel()
	api := newPushoverAPI()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	api.SaveEmailNotificationSettings(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("want 401, got %d", w.Code)
	}
}

func TestSaveEmailNotificationSettings_BadJSON_400(t *testing.T) {
	t.Parallel()
	api := newPushoverAPI()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	req = req.WithContext(pushoverClaimsCtx(req.Context()))
	w := httptest.NewRecorder()
	api.SaveEmailNotificationSettings(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
