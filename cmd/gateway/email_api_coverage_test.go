package main

// Coverage tests for the previously-untested email SMTP API handlers in
// email_api.go. All tests drive the REAL handlers through httptest with a
// Gateway whose emailService is backed by sqlmock (no real DB, no real SMTP
// send -- the test-email / send paths that would dial a network are NOT
// exercised).
//
// Auth: the handlers gate on g.validateEmailAdminAuth -> validateJWTFromRequest
// -> ValidateAuthToken. We mint a real admin JWT via a struct-literal JWTManager
// (the OAuth fallback path in ValidateAuthToken) so authenticated branches are
// reachable; the unauthenticated branch is exercised by sending no token.
//
// The JWTManager is built as a struct literal (NOT NewJWTManager) on purpose:
// NewJWTManager spawns a cleanupRoutine ticker goroutine that would race the
// -race detector against sqlmock. The literal only touches currentSecret +
// invalidatedSessions under its own mutex -- no goroutine, no ticker.
//
// Test prefix: TestEmailAPICov_ / helper prefix: emailAPICov

import (
	"bytes"
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// emailAPICovColumns mirrors the 24-column SELECT in
// AdminConfigSQL.ListSMTPConfigurationsRows verbatim.
var emailAPICovColumns = []string{
	"id", "name", "smtp_host", "smtp_port", "security_type", "username",
	"from_email", "from_name", "reply_to_email", "connection_timeout",
	"read_timeout", "max_connections", "max_emails_per_hour",
	"max_emails_per_day", "enabled", "is_default", "verify_ssl",
	"test_mode", "created_at", "updated_at", "created_by",
	"last_tested_at", "test_status", "test_error_message",
}

// emailAPICovGateway builds a Gateway whose emailService talks to a mocked
// *sql.DB and whose jwtManager can mint/validate admin tokens.
func emailAPICovGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	pool := &ConnectionPoolManager{currentDB: db}
	svc, err := NewEmailService(pool)
	if err != nil {
		t.Fatalf("NewEmailService: %v", err)
	}
	g := &Gateway{
		dbManager:      &DatabaseManager{connectionPool: pool},
		connectionPool: pool,
		emailService:   svc,
		jwtManager: &JWTManager{
			currentSecret:       []byte("emailapicov-test-secret-key-32bytes-min!!"),
			overlapPeriod:       time.Hour,
			invalidatedSessions: make(map[string]time.Time),
		},
	}
	return g, mock
}

// emailAPICovAdminReq attaches a freshly-minted admin Bearer token to r.
func emailAPICovAdminReq(t *testing.T, g *Gateway, r *http.Request) *http.Request {
	t.Helper()
	tok, err := g.jwtManager.GenerateToken("admin-uid", "admin@test", "admin", time.Hour)
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}
	r.Header.Set("Authorization", "Bearer "+tok)
	return r
}

// ---------------------------------------------------------------------------
// Unauthenticated branch (no token) -> 401 for every handler's auth gate.
// ---------------------------------------------------------------------------

func TestEmailAPICov_Unauthenticated401(t *testing.T) {
	g, _ := emailAPICovGateway(t)

	handlers := map[string]http.HandlerFunc{
		"GetSMTPConfigurations": g.GetSMTPConfigurationsHandler,
		"GetSMTPConfiguration":  g.GetSMTPConfigurationHandler,
		"CreateSMTPConfig":      g.CreateSMTPConfigurationHandler,
		"UpdateSMTPConfig":      g.UpdateSMTPConfigurationHandler,
		"DeleteSMTPConfig":      g.DeleteSMTPConfigurationHandler,
		"TestSMTPConfig":        g.TestSMTPConfigurationHandler,
		"GetEmailTemplates":     g.GetEmailTemplatesHandler,
		"GetEmailConfig":        g.GetEmailConfigHandler,
		"SaveEmailConfig":       g.SaveEmailConfigHandler,
	}

	for name, h := range handlers {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/email/x", nil)
			rec := httptest.NewRecorder()
			h(rec, req)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("%s: expected 401, got %d (body=%s)", name, rec.Code, rec.Body.String())
			}
		})
	}
}

// ---------------------------------------------------------------------------
// GetSMTPConfigurationsHandler: 200 round-trip + 500 on DB error.
// ---------------------------------------------------------------------------

func TestEmailAPICov_GetSMTPConfigurations_OK(t *testing.T) {
	g, mock := emailAPICovGateway(t)
	now := time.Now().Truncate(time.Second)

	mock.ExpectQuery(`FROM smtp_configurations`).
		WillReturnRows(sqlmock.NewRows(emailAPICovColumns).AddRow(
			"id-1", "primary", "smtp.example.com", 587, "starttls", "user",
			"from@example.com", "Privycs", nil, 10,
			60, 5, 100,
			1000, true, true, true,
			false, now, now, "creator",
			nil, nil, nil,
		))

	req := emailAPICovAdminReq(t, g, httptest.NewRequest(http.MethodGet, "/api/v1/email/smtp", nil))
	rec := httptest.NewRecorder()
	g.GetSMTPConfigurationsHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", rec.Code, rec.Body.String())
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("smtp.example.com")) {
		t.Fatalf("body missing config host: %s", rec.Body.String())
	}
}

func TestEmailAPICov_GetSMTPConfigurations_DBError500(t *testing.T) {
	g, mock := emailAPICovGateway(t)
	mock.ExpectQuery(`FROM smtp_configurations`).WillReturnError(context.DeadlineExceeded)

	req := emailAPICovAdminReq(t, g, httptest.NewRequest(http.MethodGet, "/api/v1/email/smtp", nil))
	rec := httptest.NewRecorder()
	g.GetSMTPConfigurationsHandler(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", rec.Code, rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// GetSMTPConfigurationHandler: 404 when the row is missing.
// ---------------------------------------------------------------------------

func TestEmailAPICov_GetSMTPConfiguration_NotFound404(t *testing.T) {
	g, mock := emailAPICovGateway(t)
	// GetSMTPConfigurationRow -> QueryRowContext -> ErrNoRows -> "not found".
	mock.ExpectQuery(`FROM smtp_configurations`).WillReturnError(sql.ErrNoRows)

	req := emailAPICovAdminReq(t, g, httptest.NewRequest(http.MethodGet, "/api/v1/email/smtp/missing", nil))
	req = mux.SetURLVars(req, map[string]string{"id": "missing"})
	rec := httptest.NewRecorder()
	g.GetSMTPConfigurationHandler(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d (body=%s)", rec.Code, rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// CreateSMTPConfigurationHandler: 400 bad JSON + 400 validation (missing
// required fields). Neither path touches the DB.
// ---------------------------------------------------------------------------

func TestEmailAPICov_CreateSMTPConfiguration_BadJSON400(t *testing.T) {
	g, _ := emailAPICovGateway(t)
	req := emailAPICovAdminReq(t, g, httptest.NewRequest(http.MethodPost, "/api/v1/email/smtp", bytes.NewBufferString("{not-json")))
	rec := httptest.NewRecorder()
	g.CreateSMTPConfigurationHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (body=%s)", rec.Code, rec.Body.String())
	}
}

func TestEmailAPICov_CreateSMTPConfiguration_Validation400(t *testing.T) {
	g, _ := emailAPICovGateway(t)
	// Empty required fields (name/smtp_host/from_email) -> validation error -> 400.
	req := emailAPICovAdminReq(t, g, httptest.NewRequest(http.MethodPost, "/api/v1/email/smtp", bytes.NewBufferString(`{"smtp_port":587}`)))
	rec := httptest.NewRecorder()
	g.CreateSMTPConfigurationHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (body=%s)", rec.Code, rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// UpdateSMTPConfigurationHandler: 400 bad JSON.
// ---------------------------------------------------------------------------

func TestEmailAPICov_UpdateSMTPConfiguration_BadJSON400(t *testing.T) {
	g, _ := emailAPICovGateway(t)
	req := emailAPICovAdminReq(t, g, httptest.NewRequest(http.MethodPut, "/api/v1/email/smtp/id-1", bytes.NewBufferString("nope")))
	req = mux.SetURLVars(req, map[string]string{"id": "id-1"})
	rec := httptest.NewRecorder()
	g.UpdateSMTPConfigurationHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (body=%s)", rec.Code, rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// GetEmailTemplatesHandler: 500 on DB error (clean -- no network).
// ---------------------------------------------------------------------------

func TestEmailAPICov_GetEmailTemplates_DBError500(t *testing.T) {
	g, mock := emailAPICovGateway(t)
	mock.ExpectQuery(`FROM email_templates`).WillReturnError(context.DeadlineExceeded)

	req := emailAPICovAdminReq(t, g, httptest.NewRequest(http.MethodGet, "/api/v1/email/templates", nil))
	rec := httptest.NewRecorder()
	g.GetEmailTemplatesHandler(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", rec.Code, rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// SaveEmailConfigHandler / TestEmailConfigHandler: 400 bad JSON.
// ---------------------------------------------------------------------------

func TestEmailAPICov_SaveEmailConfig_BadJSON400(t *testing.T) {
	g, _ := emailAPICovGateway(t)
	req := emailAPICovAdminReq(t, g, httptest.NewRequest(http.MethodPost, "/api/v1/email/config", bytes.NewBufferString("{")))
	rec := httptest.NewRecorder()
	g.SaveEmailConfigHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (body=%s)", rec.Code, rec.Body.String())
	}
}

func TestEmailAPICov_TestEmailConfig_BadJSON400(t *testing.T) {
	g, _ := emailAPICovGateway(t)
	req := emailAPICovAdminReq(t, g, httptest.NewRequest(http.MethodPost, "/api/v1/email/config/test", bytes.NewBufferString("{")))
	rec := httptest.NewRecorder()
	g.TestEmailConfigHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (body=%s)", rec.Code, rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// SendTestEmailHandler / SendEmailFromTemplateHandler: 400 bad JSON (these do
// NOT reach the SMTP-dial path on a bad body).
// ---------------------------------------------------------------------------

func TestEmailAPICov_SendTestEmail_BadJSON400(t *testing.T) {
	g, _ := emailAPICovGateway(t)
	req := emailAPICovAdminReq(t, g, httptest.NewRequest(http.MethodPost, "/api/v1/email/smtp/id-1/test-email", bytes.NewBufferString("{")))
	req = mux.SetURLVars(req, map[string]string{"id": "id-1"})
	rec := httptest.NewRecorder()
	g.SendTestEmailHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (body=%s)", rec.Code, rec.Body.String())
	}
}

func TestEmailAPICov_SendEmailFromTemplate_BadJSON400(t *testing.T) {
	g, _ := emailAPICovGateway(t)
	req := emailAPICovAdminReq(t, g, httptest.NewRequest(http.MethodPost, "/api/v1/email/send-template", bytes.NewBufferString("{")))
	rec := httptest.NewRecorder()
	g.SendEmailFromTemplateHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (body=%s)", rec.Code, rec.Body.String())
	}
}
