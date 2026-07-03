package main

// Coverage tests for email_business_logic.go.
//
// Strategy: build an EmailBusinessLogic backed by an EmailService whose
// connectionPool points at the shared no-expectations sqlmock DB manager's
// pool, so any real DB-backed lookup errors out before the handler would
// otherwise reach real SMTP network I/O (net.Dial). Validation-error
// branches are exercised directly (no DB touch at all).
//
// TestFrontendEmailConfig is intentionally NOT covered here: it has no
// validation gate and goes straight to EmailService.SendEmail, which (for
// a non-test-mode config) performs a real net.Dial to the configured SMTP
// host/port with no bounded timeout when ConnectionTimeout is zero --
// unsafe to exercise in a shared test binary.

import (
	"context"
	"strings"
	"testing"
)

func p2emaibusilogiBizLogic(t *testing.T) *EmailBusinessLogic {
	dbm := newSQLMockDBManager(t)
	es := &EmailService{
		connectionPool: dbm.connectionPool,
		config:         &EmailConfig{DefaultFromName: "Privycs"},
	}
	return NewEmailBusinessLogic(es)
}

// ---------------------------------------------------------------------
// SendTestEmail
// ---------------------------------------------------------------------

func TestP2EmaiBusiLogiSendTestEmail_InvalidEmailReturnsValidationError(t *testing.T) {
	t.Parallel()
	ebl := p2emaibusilogiBizLogic(t)
	err := ebl.SendTestEmail(context.Background(), "cfg-1", &TestEmailRequest{ToEmail: "not-an-email"})
	if err == nil {
		t.Fatal("expected validation error for invalid email, got nil")
	}
}

func TestP2EmaiBusiLogiSendTestEmail_MissingToEmailReturnsValidationError(t *testing.T) {
	t.Parallel()
	ebl := p2emaibusilogiBizLogic(t)
	err := ebl.SendTestEmail(context.Background(), "cfg-1", &TestEmailRequest{})
	if err == nil {
		t.Fatal("expected validation error for missing to_email, got nil")
	}
}

func TestP2EmaiBusiLogiSendTestEmail_ConfigLookupDBErrorPropagates(t *testing.T) {
	t.Parallel()
	ebl := p2emaibusilogiBizLogic(t)
	err := ebl.SendTestEmail(context.Background(), "cfg-1", &TestEmailRequest{ToEmail: "user@example.com"})
	if err == nil {
		t.Fatal("expected error from SMTP config lookup against unmocked DB, got nil")
	}
}

// ---------------------------------------------------------------------
// SendEmailFromTemplate
// ---------------------------------------------------------------------

func TestP2EmaiBusiLogiSendEmailFromTemplate_MissingTemplateKeyReturnsValidationError(t *testing.T) {
	t.Parallel()
	ebl := p2emaibusilogiBizLogic(t)
	_, err := ebl.SendEmailFromTemplate(context.Background(), &TemplateEmailRequest{ToEmail: "user@example.com"}, "user-1")
	if err == nil {
		t.Fatal("expected validation error for missing template_key, got nil")
	}
}

func TestP2EmaiBusiLogiSendEmailFromTemplate_InvalidEmailReturnsValidationError(t *testing.T) {
	t.Parallel()
	ebl := p2emaibusilogiBizLogic(t)
	_, err := ebl.SendEmailFromTemplate(context.Background(), &TemplateEmailRequest{TemplateKey: "welcome", ToEmail: "not-an-email"}, "user-1")
	if err == nil {
		t.Fatal("expected validation error for invalid email, got nil")
	}
}

func TestP2EmaiBusiLogiSendEmailFromTemplate_RenderDBErrorPropagates(t *testing.T) {
	t.Parallel()
	ebl := p2emaibusilogiBizLogic(t)
	_, err := ebl.SendEmailFromTemplate(context.Background(), &TemplateEmailRequest{TemplateKey: "welcome", ToEmail: "user@example.com"}, "user-1")
	if err == nil {
		t.Fatal("expected error from template render against unmocked DB, got nil")
	}
}

// ---------------------------------------------------------------------
// SaveFrontendEmailConfig
// ---------------------------------------------------------------------

func TestP2EmaiBusiLogiSaveFrontendEmailConfig_InvalidConfigReturnsValidationError(t *testing.T) {
	t.Parallel()
	ebl := p2emaibusilogiBizLogic(t)
	err := ebl.SaveFrontendEmailConfig(context.Background(), &FrontendEmailConfig{Enabled: true}, "user-1")
	if err == nil {
		t.Fatal("expected validation error for enabled config missing host, got nil")
	}
}

func TestP2EmaiBusiLogiSaveFrontendEmailConfig_DBErrorWrapsMessage(t *testing.T) {
	t.Parallel()
	ebl := p2emaibusilogiBizLogic(t)
	cfg := &FrontendEmailConfig{
		Enabled:   true,
		Host:      "smtp.example.com",
		Port:      587,
		Username:  "user",
		FromEmail: "noreply@example.com",
		FromName:  "Privycs",
	}
	err := ebl.SaveFrontendEmailConfig(context.Background(), cfg, "user-1")
	if err == nil {
		t.Fatal("expected error from SMTP configuration lookup against unmocked DB, got nil")
	}
	if !strings.Contains(err.Error(), "failed to get SMTP configurations") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestP2EmaiBusiLogiSaveFrontendEmailConfig_DisabledConfigSkipsValidation(t *testing.T) {
	t.Parallel()
	ebl := p2emaibusilogiBizLogic(t)
	// Enabled=false -> validateFrontendEmailConfig short-circuits to nil,
	// so the call proceeds straight to the (erroring) DB lookup.
	err := ebl.SaveFrontendEmailConfig(context.Background(), &FrontendEmailConfig{Enabled: false}, "user-1")
	if err == nil {
		t.Fatal("expected error from SMTP configuration lookup against unmocked DB, got nil")
	}
}
