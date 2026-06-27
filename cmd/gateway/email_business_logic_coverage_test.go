package main

// Coverage tests for email_business_logic.go.
//
// These cover the validation-driven early-return branches (no DB touched),
// the pure findTargetConfigForUpdate selector, and the sqlmock-driven config
// lookups (GetActiveEmailConfig, SendEmailImmediately no-config path, the
// thin GetSMTP*/GetEmailTemplates wrappers). No handler that sends a real
// email or shells out is exercised: every test stops at a validation error,
// a pure selection, or a DB-error/no-config branch before SendEmail is reached.
//
// Unique names: emCov* helpers, TestEmCov* tests.

import (
	"context"
	"database/sql/driver"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// emCovTime is a stable timestamp for the created_at/updated_at columns.
var emCovTime = time.Date(2026, 6, 25, 12, 0, 0, 0, time.UTC)

// emCovBL builds an EmailBusinessLogic whose EmailService is backed by the
// supplied sqlmock *ConnectionPoolManager. config/defaultSMTP stay nil; the
// tests below never reach code that dereferences them.
func emCovBL(mock sqlmock.Sqlmock, pool *ConnectionPoolManager) *EmailBusinessLogic {
	return NewEmailBusinessLogic(&EmailService{connectionPool: pool})
}

// emCovPool returns a ConnectionPoolManager + mock backed by a fresh sqlmock
// DB with no registered expectations unless the test adds them.
func emCovPool(t *testing.T) (*ConnectionPoolManager, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &ConnectionPoolManager{currentDB: db}, mock
}

// emCovSMTPCols mirrors the ListSMTPConfigurationsRows SELECT (24 cols).
var emCovSMTPCols = []string{
	"id", "name", "smtp_host", "smtp_port", "security_type", "username",
	"from_email", "from_name", "reply_to_email", "connection_timeout",
	"read_timeout", "max_connections", "max_emails_per_hour",
	"max_emails_per_day", "enabled", "is_default", "verify_ssl",
	"test_mode", "created_at", "updated_at", "created_by",
	"last_tested_at", "test_status", "test_error_message",
}

func emCovSMTPRow(id, name string, enabled, isDefault bool) []driver.Value {
	return []driver.Value{
		id, name, "smtp.example.com", 587, "STARTTLS", "user@example.com",
		"from@example.com", "Privycs", nil, 30,
		30, 10, 100,
		1000, enabled, isDefault, true,
		false, emCovTime, emCovTime, nil,
		nil, nil, nil,
	}
}

// ----------------------------------------------------------------------------
// Validation-driven early returns (no DB).
// ----------------------------------------------------------------------------

func TestEmCovCreateSMTPConfiguration_ValidationError(t *testing.T) {
	t.Parallel()
	pool, mock := emCovPool(t)
	bl := emCovBL(mock, pool)
	// Missing Name -> validateSMTPConfiguration(false) errors before any DB.
	err := bl.CreateSMTPConfiguration(context.Background(),
		&SMTPConfiguration{SMTPHost: "h", FromEmail: "a@b.com"}, "user-1")
	if err == nil {
		t.Fatal("expected validation error for missing name")
	}
}

func TestEmCovUpdateSMTPConfiguration_ValidationError(t *testing.T) {
	t.Parallel()
	pool, mock := emCovPool(t)
	bl := emCovBL(mock, pool)
	// isUpdate=true skips required-field checks but still validates email format.
	err := bl.UpdateSMTPConfiguration(context.Background(), "cfg-1",
		&SMTPConfiguration{FromEmail: "not-an-email"}, "user-1")
	if err == nil {
		t.Fatal("expected validation error for bad from email")
	}
}

func TestEmCovSendTestEmail_ValidationError(t *testing.T) {
	t.Parallel()
	pool, mock := emCovPool(t)
	bl := emCovBL(mock, pool)
	// Empty ToEmail -> validateTestEmailRequest errors before SMTP lookup.
	err := bl.SendTestEmail(context.Background(), "cfg-1", &TestEmailRequest{})
	if err == nil {
		t.Fatal("expected validation error for missing to_email")
	}
}

func TestEmCovSendEmailFromTemplate_ValidationError(t *testing.T) {
	t.Parallel()
	pool, mock := emCovPool(t)
	bl := emCovBL(mock, pool)
	// Missing TemplateKey -> validateTemplateEmailRequest errors.
	_, err := bl.SendEmailFromTemplate(context.Background(),
		&TemplateEmailRequest{ToEmail: "a@b.com"}, "user-1")
	if err == nil {
		t.Fatal("expected validation error for missing template_key")
	}
}

func TestEmCovSaveFrontendEmailConfig_ValidationError(t *testing.T) {
	t.Parallel()
	pool, mock := emCovPool(t)
	bl := emCovBL(mock, pool)
	// Enabled=true with empty host -> validateFrontendEmailConfig errors before DB.
	err := bl.SaveFrontendEmailConfig(context.Background(),
		&FrontendEmailConfig{Enabled: true}, "user-1")
	if err == nil {
		t.Fatal("expected validation error for missing host")
	}
}

// ----------------------------------------------------------------------------
// findTargetConfigForUpdate -- pure selector, no DB.
// ----------------------------------------------------------------------------

func TestEmCovFindTargetConfigForUpdate(t *testing.T) {
	t.Parallel()
	bl := NewEmailBusinessLogic(&EmailService{})

	// Nil/empty -> nil.
	if got := bl.findTargetConfigForUpdate(nil); got != nil {
		t.Errorf("empty slice should yield nil, got %+v", got)
	}

	// IsDefault wins over everything else.
	def := &SMTPConfiguration{ID: "d", IsDefault: true}
	named := &SMTPConfiguration{ID: "n", Name: "Default SMTP"}
	first := &SMTPConfiguration{ID: "f"}
	if got := bl.findTargetConfigForUpdate([]*SMTPConfiguration{first, named, def}); got != def {
		t.Errorf("IsDefault config must win, got %+v", got)
	}

	// No default -> "Default SMTP" by name wins.
	if got := bl.findTargetConfigForUpdate([]*SMTPConfiguration{first, named}); got != named {
		t.Errorf("named Default SMTP must win, got %+v", got)
	}

	// Neither -> first config.
	if got := bl.findTargetConfigForUpdate([]*SMTPConfiguration{first}); got != first {
		t.Errorf("first config fallback, got %+v", got)
	}
}

// ----------------------------------------------------------------------------
// GetActiveEmailConfig -- sqlmock-driven selection.
// ----------------------------------------------------------------------------

func TestEmCovGetActiveEmailConfig_DBError(t *testing.T) {
	t.Parallel()
	pool, mock := emCovPool(t)
	bl := emCovBL(mock, pool)
	mock.ExpectQuery(`FROM smtp_configurations`).WillReturnError(errors.New("boom"))
	if _, err := bl.GetActiveEmailConfig(context.Background()); err == nil {
		t.Fatal("expected DB error")
	}
}

func TestEmCovGetActiveEmailConfig_PrefersDefaultEnabled(t *testing.T) {
	t.Parallel()
	pool, mock := emCovPool(t)
	bl := emCovBL(mock, pool)
	rows := sqlmock.NewRows(emCovSMTPCols)
	// A disabled-default first, then an enabled-default second: the enabled
	// default must be the one returned.
	addEmCovRow(rows, emCovSMTPRow("a", "A", false, true)) // default but disabled
	addEmCovRow(rows, emCovSMTPRow("b", "B", true, true))  // default + enabled
	mock.ExpectQuery(`FROM smtp_configurations`).WillReturnRows(rows)
	got, err := bl.GetActiveEmailConfig(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.ID != "b" {
		t.Errorf("expected enabled default 'b', got %+v", got)
	}
}

func TestEmCovGetActiveEmailConfig_FallsBackToFirstEnabled(t *testing.T) {
	t.Parallel()
	pool, mock := emCovPool(t)
	bl := emCovBL(mock, pool)
	rows := sqlmock.NewRows(emCovSMTPCols)
	addEmCovRow(rows, emCovSMTPRow("a", "A", false, false)) // disabled
	addEmCovRow(rows, emCovSMTPRow("b", "B", true, false))  // first enabled
	mock.ExpectQuery(`FROM smtp_configurations`).WillReturnRows(rows)
	got, err := bl.GetActiveEmailConfig(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.ID != "b" {
		t.Errorf("expected first enabled 'b', got %+v", got)
	}
}

// ----------------------------------------------------------------------------
// SendEmailImmediately -- no-config + DB-error branches (never reaches SendEmail).
// ----------------------------------------------------------------------------

func TestEmCovSendEmailImmediately_GetConfigsDBError(t *testing.T) {
	t.Parallel()
	pool, mock := emCovPool(t)
	bl := emCovBL(mock, pool)
	mock.ExpectQuery(`FROM smtp_configurations`).WillReturnError(errors.New("boom"))
	err := bl.SendEmailImmediately(context.Background(), &EmailQueueItem{})
	if err == nil {
		t.Fatal("expected error when listing configurations fails")
	}
}

func TestEmCovSendEmailImmediately_NoEnabledConfig(t *testing.T) {
	t.Parallel()
	pool, mock := emCovPool(t)
	bl := emCovBL(mock, pool)
	// All configs disabled -> defaultConfig stays nil -> documented error.
	rows := sqlmock.NewRows(emCovSMTPCols)
	addEmCovRow(rows, emCovSMTPRow("a", "A", false, false))
	mock.ExpectQuery(`FROM smtp_configurations`).WillReturnRows(rows)
	err := bl.SendEmailImmediately(context.Background(), &EmailQueueItem{})
	if err == nil {
		t.Fatal("expected 'no enabled SMTP configuration available' error")
	}
}

// ----------------------------------------------------------------------------
// Thin pass-through wrappers -- DB-error branches.
// ----------------------------------------------------------------------------

func TestEmCovGetSMTPConfigurations_DBError(t *testing.T) {
	t.Parallel()
	pool, mock := emCovPool(t)
	bl := emCovBL(mock, pool)
	mock.ExpectQuery(`FROM smtp_configurations`).WillReturnError(errors.New("boom"))
	if _, err := bl.GetSMTPConfigurations(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestEmCovGetSMTPConfiguration_DBError(t *testing.T) {
	t.Parallel()
	pool, mock := emCovPool(t)
	bl := emCovBL(mock, pool)
	mock.ExpectQuery(`FROM smtp_configurations`).WillReturnError(errors.New("boom"))
	if _, err := bl.GetSMTPConfiguration(context.Background(), "cfg-1"); err == nil {
		t.Fatal("expected error")
	}
}

func TestEmCovGetEmailTemplates_DBError(t *testing.T) {
	t.Parallel()
	pool, mock := emCovPool(t)
	bl := emCovBL(mock, pool)
	mock.ExpectQuery(`FROM email_templates`).WillReturnError(errors.New("boom"))
	if _, err := bl.GetEmailTemplates(context.Background(), "system"); err == nil {
		t.Fatal("expected error")
	}
}

func TestEmCovDeleteSMTPConfiguration_DBError(t *testing.T) {
	t.Parallel()
	pool, mock := emCovPool(t)
	bl := emCovBL(mock, pool)
	// No expectation registered -> the delete's first query errors.
	if err := bl.DeleteSMTPConfiguration(context.Background(), "cfg-1"); err == nil {
		t.Fatal("expected error")
	}
}

func TestEmCovTestSMTPConfiguration_DBError(t *testing.T) {
	t.Parallel()
	pool, mock := emCovPool(t)
	bl := emCovBL(mock, pool)
	// Config lookup fails -> error before any SMTP dial.
	if err := bl.TestSMTPConfiguration(context.Background(), "cfg-1"); err == nil {
		t.Fatal("expected error")
	}
}

// addEmCovRow appends a single emCovSMTPRow to a sqlmock.Rows builder.
func addEmCovRow(rows *sqlmock.Rows, r []driver.Value) {
	rows.AddRow(r...)
}
