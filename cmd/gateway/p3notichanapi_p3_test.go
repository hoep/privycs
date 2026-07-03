package main

// Coverage for cmd/gateway/notification_channel_api.go HTTP handlers:
//   HandleSaveTelegramConfig, HandleTestTelegram, HandleSelfTestNotification.
//
// All three call GetUserClaims(r) first, which reads a *JWTClaims from the
// request context under ctxKeyUserClaims. With no value present, ok is
// false and every handler returns 401 immediately -- exercised here with a
// zero-value *Gateway. HandleSaveTelegramConfig's malformed-JSON branch and
// HandleTestTelegram's "service not available" branch are also exercised
// with an authenticated request context, using a *NotificationDispatcher
// built directly (not via its constructor) so its unexported fields stay
// nil/zero for the branches under test.

import (
	"bytes"
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"
)

// p3NotiChanApiAuthedRequest returns a copy of req carrying claims in the
// context the way the real auth middleware would.
func p3NotiChanApiAuthedRequest(req *http.Request, userID string) *http.Request {
	claims := &JWTClaims{UserID: userID}
	ctx := context.WithValue(req.Context(), ctxKeyUserClaims, claims)
	return req.WithContext(ctx)
}

// --- HandleSaveTelegramConfig ---

func TestP3NotiChanApiHandleSaveTelegramConfigNoAuth(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/notifications/telegram", bytes.NewBufferString(`{}`))
	rec := httptest.NewRecorder()

	g.HandleSaveTelegramConfig(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestP3NotiChanApiHandleSaveTelegramConfigBadJSON(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/notifications/telegram", bytes.NewBufferString("not-json"))
	req = p3NotiChanApiAuthedRequest(req, "user-1")
	rec := httptest.NewRecorder()

	g.HandleSaveTelegramConfig(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

// --- HandleTestTelegram ---

func TestP3NotiChanApiHandleTestTelegramNoAuth(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/notifications/telegram/test", nil)
	rec := httptest.NewRecorder()

	g.HandleTestTelegram(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestP3NotiChanApiHandleTestTelegramServiceUnavailable(t *testing.T) {
	// notificationDispatcher is a real, non-nil struct with a nil
	// telegramService, so the handler's nil-check branch is hit without a
	// nil-pointer dereference on g.notificationDispatcher itself.
	g := &Gateway{notificationDispatcher: &NotificationDispatcher{}}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/notifications/telegram/test", nil)
	req = p3NotiChanApiAuthedRequest(req, "user-1")
	rec := httptest.NewRecorder()

	g.HandleTestTelegram(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
}

// --- HandleSelfTestNotification ---

func TestP3NotiChanApiHandleSelfTestNotificationNoAuth(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/notifications/self-test", nil)
	rec := httptest.NewRecorder()

	g.HandleSelfTestNotification(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestP3NotiChanApiHandleSelfTestNotificationDBUnavailable(t *testing.T) {
	// getDB returning nil makes SendTestNotificationToUser fail fast with
	// "database unavailable" instead of touching a real database or
	// panicking on a nil getDB func field.
	dispatcher := NewNotificationDispatcher(func() *sql.DB { return nil }, nil, nil, nil, nil, nil)
	g := &Gateway{notificationDispatcher: dispatcher}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/notifications/self-test", nil)
	req = p3NotiChanApiAuthedRequest(req, "user-1")
	rec := httptest.NewRecorder()

	g.HandleSelfTestNotification(rec, req)

	// SendTestNotificationToUser returns an error (nil getDB / nil db), which
	// the handler renders as a 200 with {"success":false,...} JSON body
	// (it never calls WriteHeader with an error status here).
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte(`"success":false`)) {
		t.Errorf("body = %s, want success:false", rec.Body.String())
	}
}
