package main

// Coverage tests for webhook_notification_service.go (WS5 monolith grind).
// Exercises NewWebhookService, getUserConfig (sqlmock) and SendNotification
// against a local httptest server (never a real external endpoint).

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// whNewServiceWithMock returns a WebhookService whose getDB closure yields the
// sqlmock-backed *sql.DB, plus the mock controller.
func whNewServiceWithMock(t *testing.T) (*WebhookService, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return NewWebhookService(func() *sql.DB { return db }), mock
}

const whConfigQuery = "SELECT COALESCE\\(webhook_enabled"

func TestWebhook_NewWebhookService_Defaults(t *testing.T) {
	svc := NewWebhookService(func() *sql.DB { return nil })
	if svc == nil {
		t.Fatal("NewWebhookService returned nil")
	}
	if svc.httpClient == nil {
		t.Fatal("expected an http client to be wired")
	}
	if svc.httpClient.Timeout == 0 {
		t.Error("expected a non-zero http client timeout")
	}
	if svc.getDB == nil {
		t.Error("expected getDB closure to be set")
	}
}

func TestWebhook_getUserConfig_HappyAllFields(t *testing.T) {
	svc, mock := whNewServiceWithMock(t)
	rows := sqlmock.NewRows([]string{"webhook_enabled", "webhook_url", "webhook_secret", "webhook_notifications"}).
		AddRow(true, "https://hook.example/x", "topsecret", []byte(`{"vpn":true}`))
	mock.ExpectQuery(whConfigQuery).WithArgs("u-1").WillReturnRows(rows)

	cfg, err := svc.getUserConfig("u-1")
	if err != nil {
		t.Fatalf("getUserConfig: %v", err)
	}
	if !cfg.Enabled {
		t.Error("expected Enabled true")
	}
	if cfg.URL != "https://hook.example/x" {
		t.Errorf("URL = %q", cfg.URL)
	}
	if cfg.Secret != "topsecret" {
		t.Errorf("Secret = %q", cfg.Secret)
	}
	if cfg.Notifications == nil || cfg.Notifications["vpn"] != true {
		t.Errorf("Notifications = %v", cfg.Notifications)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWebhook_getUserConfig_NullColumns(t *testing.T) {
	svc, mock := whNewServiceWithMock(t)
	rows := sqlmock.NewRows([]string{"webhook_enabled", "webhook_url", "webhook_secret", "webhook_notifications"}).
		AddRow(false, nil, nil, nil)
	mock.ExpectQuery(whConfigQuery).WithArgs("u-2").WillReturnRows(rows)

	cfg, err := svc.getUserConfig("u-2")
	if err != nil {
		t.Fatalf("getUserConfig: %v", err)
	}
	if cfg.Enabled {
		t.Error("expected Enabled false")
	}
	if cfg.URL != "" || cfg.Secret != "" {
		t.Errorf("expected empty URL/Secret, got %q/%q", cfg.URL, cfg.Secret)
	}
	if cfg.Notifications != nil {
		t.Errorf("expected nil Notifications for null JSON, got %v", cfg.Notifications)
	}
}

func TestWebhook_getUserConfig_QueryError(t *testing.T) {
	svc, mock := whNewServiceWithMock(t)
	mock.ExpectQuery(whConfigQuery).WithArgs("missing").WillReturnError(sql.ErrNoRows)

	if _, err := svc.getUserConfig("missing"); err == nil {
		t.Fatal("expected error from getUserConfig on no rows")
	}
}

func TestWebhook_SendNotification_NotConfigured(t *testing.T) {
	svc, mock := whNewServiceWithMock(t)
	// Enabled=false short-circuits before any HTTP call.
	rows := sqlmock.NewRows([]string{"webhook_enabled", "webhook_url", "webhook_secret", "webhook_notifications"}).
		AddRow(false, "", nil, nil)
	mock.ExpectQuery(whConfigQuery).WithArgs("u-3").WillReturnRows(rows)

	err := svc.SendNotification(context.Background(), "u-3", "evt", "t", "m", "info", "vpn", nil)
	if err == nil {
		t.Fatal("expected error when webhook not configured")
	}
	if !strings.Contains(err.Error(), "not configured") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestWebhook_SendNotification_ConfigError(t *testing.T) {
	svc, mock := whNewServiceWithMock(t)
	mock.ExpectQuery(whConfigQuery).WithArgs("u-err").WillReturnError(sql.ErrConnDone)

	err := svc.SendNotification(context.Background(), "u-err", "evt", "t", "m", "info", "vpn", nil)
	if err == nil {
		t.Fatal("expected error when config read fails")
	}
	if !strings.Contains(err.Error(), "failed to get webhook config") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestWebhook_SendNotification_SuccessWithSignature(t *testing.T) {
	const secret = "shh"
	var gotSig, gotCT, gotUA string
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotSig = r.Header.Get("X-Privycs-Signature-256")
		gotCT = r.Header.Get("Content-Type")
		gotUA = r.Header.Get("User-Agent")
		gotBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	svc, mock := whNewServiceWithMock(t)
	rows := sqlmock.NewRows([]string{"webhook_enabled", "webhook_url", "webhook_secret", "webhook_notifications"}).
		AddRow(true, srv.URL, secret, []byte(`{}`))
	mock.ExpectQuery(whConfigQuery).WithArgs("u-ok").WillReturnRows(rows)

	meta := map[string]interface{}{"k": "v"}
	if err := svc.SendNotification(context.Background(), "u-ok", "peer_up", "Title", "Body", "success", "vpn", meta); err != nil {
		t.Fatalf("SendNotification: %v", err)
	}

	if gotCT != "application/json" {
		t.Errorf("Content-Type = %q", gotCT)
	}
	if gotUA != "Privycs-Webhook/1.0" {
		t.Errorf("User-Agent = %q", gotUA)
	}

	// Verify the HMAC signature matches the delivered body.
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(gotBody)
	want := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	if gotSig != want {
		t.Errorf("signature mismatch: got %q want %q", gotSig, want)
	}

	// Verify the payload round-trips with the supplied fields.
	var payload WebhookPayload
	if err := json.Unmarshal(gotBody, &payload); err != nil {
		t.Fatalf("payload unmarshal: %v", err)
	}
	if payload.Event != "peer_up" || payload.Title != "Title" || payload.Severity != "success" {
		t.Errorf("payload fields wrong: %+v", payload)
	}
	if payload.Metadata["k"] != "v" {
		t.Errorf("metadata not delivered: %v", payload.Metadata)
	}
}

func TestWebhook_SendNotification_NoSecretNoSignature(t *testing.T) {
	var sigSeen string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sigSeen = r.Header.Get("X-Privycs-Signature-256")
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(srv.Close)

	svc, mock := whNewServiceWithMock(t)
	rows := sqlmock.NewRows([]string{"webhook_enabled", "webhook_url", "webhook_secret", "webhook_notifications"}).
		AddRow(true, srv.URL, nil, nil)
	mock.ExpectQuery(whConfigQuery).WithArgs("u-nosig").WillReturnRows(rows)

	if err := svc.SendNotification(context.Background(), "u-nosig", "e", "t", "m", "info", "c", nil); err != nil {
		t.Fatalf("SendNotification: %v", err)
	}
	if sigSeen != "" {
		t.Errorf("expected no signature header without secret, got %q", sigSeen)
	}
}

func TestWebhook_SendNotification_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("boom"))
	}))
	t.Cleanup(srv.Close)

	svc, mock := whNewServiceWithMock(t)
	rows := sqlmock.NewRows([]string{"webhook_enabled", "webhook_url", "webhook_secret", "webhook_notifications"}).
		AddRow(true, srv.URL, nil, nil)
	mock.ExpectQuery(whConfigQuery).WithArgs("u-500").WillReturnRows(rows)

	err := svc.SendNotification(context.Background(), "u-500", "e", "t", "m", "info", "c", nil)
	if err == nil {
		t.Fatal("expected error for 5xx response")
	}
	if !strings.Contains(err.Error(), "500") || !strings.Contains(err.Error(), "boom") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestWebhook_SendNotification_BadURLRequestError(t *testing.T) {
	svc, mock := whNewServiceWithMock(t)
	// A URL with a control character makes http.NewRequestWithContext fail.
	rows := sqlmock.NewRows([]string{"webhook_enabled", "webhook_url", "webhook_secret", "webhook_notifications"}).
		AddRow(true, "http://exa\x7fmple/bad", nil, nil)
	mock.ExpectQuery(whConfigQuery).WithArgs("u-badurl").WillReturnRows(rows)

	err := svc.SendNotification(context.Background(), "u-badurl", "e", "t", "m", "info", "c", nil)
	if err == nil {
		t.Fatal("expected error for malformed URL")
	}
}
