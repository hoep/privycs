package main

// Coverage tests for notification_threshold_api_handlers.go
// validation branches (Phase F-271).

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newNotifThresholdAPI() *NotificationThresholdAPI {
	return &NotificationThresholdAPI{}
}

// notifClaimsCtx mirrors the bare untyped "user_claims" key used by
// auth_middleware. See oauth_api_validation_test.go for rationale.
//
//nolint:staticcheck // SA1029: must match auth_middleware untyped key
func notifClaimsCtx(parent context.Context) context.Context {
	return context.WithValue(parent, ctxKeyUserClaims, &JWTClaims{
		UserID: "test-user",
		Role:   "user",
	})
}

// ---------------------------------------------------------------------------
// UpdateThresholds
// ---------------------------------------------------------------------------

func TestUpdateThresholds_NoClaims_401(t *testing.T) {
	t.Parallel()
	api := newNotifThresholdAPI()
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	api.UpdateThresholds(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("want 401, got %d", w.Code)
	}
}

func TestUpdateThresholds_BadJSON_400(t *testing.T) {
	t.Parallel()
	api := newNotifThresholdAPI()
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString("not-json"))
	req = req.WithContext(notifClaimsCtx(req.Context()))
	w := httptest.NewRecorder()
	api.UpdateThresholds(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// ApplyPreset
// ---------------------------------------------------------------------------

func TestApplyPreset_NoClaims_401(t *testing.T) {
	t.Parallel()
	api := newNotifThresholdAPI()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	api.ApplyPreset(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("want 401, got %d", w.Code)
	}
}

func TestApplyPreset_WrongMethod_405(t *testing.T) {
	t.Parallel()
	api := newNotifThresholdAPI()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	api.ApplyPreset(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("want 405, got %d", w.Code)
	}
}

func TestApplyPreset_BadJSON_400(t *testing.T) {
	t.Parallel()
	api := newNotifThresholdAPI()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	req = req.WithContext(notifClaimsCtx(req.Context()))
	w := httptest.NewRecorder()
	api.ApplyPreset(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: preset allow-list is exactly {relaxed, balanced,
// aggressive}. Unknown names hit the default branch and return 400
// with the allow-list spelled out.
func TestApplyPreset_InvalidPreset_400(t *testing.T) {
	t.Parallel()
	api := newNotifThresholdAPI()
	body := `{"preset":"telepathy"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	req = req.WithContext(notifClaimsCtx(req.Context()))
	w := httptest.NewRecorder()
	api.ApplyPreset(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "relaxed") {
		t.Errorf("wording: %s", w.Body.String())
	}
}
