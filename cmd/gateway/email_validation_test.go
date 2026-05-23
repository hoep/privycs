package main

// Tests for email_validation.go (8 funcs, all 0%) +
// 2 trivially-testable helpers from email_business_logic.go
// (NewEmailBusinessLogic + findTargetConfigForUpdate).
// All pure -- no DB, no SMTP, no network.

import (
	"strings"
	"testing"
)

// ============================================================================
// EmailValidationError -- Error() method
// ============================================================================

func TestEmailValidationError_Error(t *testing.T) {
	t.Parallel()
	err := &EmailValidationError{Field: "host", Message: "host is required"}
	// Contract: Error() returns the Message verbatim (Field is metadata only).
	if err.Error() != "host is required" {
		t.Errorf("Error() = %q want %q", err.Error(), "host is required")
	}
}

// ============================================================================
// validateSMTPConfiguration -- create vs update + sanitisation contract
// ============================================================================

func TestValidateSMTPConfiguration_CreateRequiresName(t *testing.T) {
	t.Parallel()
	cfg := &SMTPConfiguration{SMTPHost: "smtp.example.com", FromEmail: "f@x.com"}
	err := validateSMTPConfiguration(cfg, false /*isUpdate*/)
	if err == nil {
		t.Fatal("missing name on create must error")
	}
	vErr, ok := err.(*EmailValidationError)
	if !ok || vErr.Field != "name" {
		t.Errorf("err = %+v, want EmailValidationError(Field=name)", err)
	}
}

func TestValidateSMTPConfiguration_CreateRequiresHost(t *testing.T) {
	t.Parallel()
	cfg := &SMTPConfiguration{Name: "main", FromEmail: "f@x.com"}
	err := validateSMTPConfiguration(cfg, false)
	if err == nil {
		t.Fatal("missing host must error")
	}
	if vErr, _ := err.(*EmailValidationError); vErr == nil || vErr.Field != "smtp_host" {
		t.Errorf("Field = %v", vErr)
	}
}

func TestValidateSMTPConfiguration_CreateRequiresFromEmail(t *testing.T) {
	t.Parallel()
	cfg := &SMTPConfiguration{Name: "main", SMTPHost: "smtp.example.com"}
	err := validateSMTPConfiguration(cfg, false)
	if err == nil {
		t.Fatal("missing from_email must error")
	}
	if vErr, _ := err.(*EmailValidationError); vErr == nil || vErr.Field != "from_email" {
		t.Errorf("Field = %v", vErr)
	}
}

func TestValidateSMTPConfiguration_UpdateSkipsRequiredFields(t *testing.T) {
	t.Parallel()
	// Empty struct on update: required-field checks are skipped, so the
	// only failure mode is an invalid email format -- and ours has none.
	cfg := &SMTPConfiguration{}
	if err := validateSMTPConfiguration(cfg, true /*isUpdate*/); err != nil {
		t.Errorf("update with empty fields should be allowed: %v", err)
	}
	// Sanitisation contract still applies even on update.
	if cfg.SMTPPort != 587 || cfg.SecurityType != "STARTTLS" {
		t.Errorf("sanitised defaults missing: port=%d sec=%q", cfg.SMTPPort, cfg.SecurityType)
	}
}

func TestValidateSMTPConfiguration_RejectsInvalidFromEmail(t *testing.T) {
	t.Parallel()
	cfg := &SMTPConfiguration{Name: "n", SMTPHost: "h", FromEmail: "not-an-email"}
	err := validateSMTPConfiguration(cfg, false)
	if vErr, _ := err.(*EmailValidationError); vErr == nil || vErr.Field != "from_email" {
		t.Errorf("invalid from_email not caught: %v", err)
	}
}

func TestValidateSMTPConfiguration_RejectsInvalidReplyTo(t *testing.T) {
	t.Parallel()
	cfg := &SMTPConfiguration{Name: "n", SMTPHost: "h", FromEmail: "f@x.com", ReplyToEmail: "bad-format"}
	err := validateSMTPConfiguration(cfg, false)
	if vErr, _ := err.(*EmailValidationError); vErr == nil || vErr.Field != "reply_to_email" {
		t.Errorf("invalid reply_to not caught: %v", err)
	}
}

// CRITICAL CONTRACT PIN: invalid port + invalid SecurityType are MUTATED
// to safe defaults (not rejected). A future refactor that "tightens"
// the validator to reject these would break every existing SMTP
// configuration form, including those produced by the legacy frontend.
func TestValidateSMTPConfiguration_SanitisesInvalidPort(t *testing.T) {
	t.Parallel()
	cases := []int{-1, 0, 99999}
	for _, p := range cases {
		cfg := &SMTPConfiguration{Name: "n", SMTPHost: "h", FromEmail: "f@x.com", SMTPPort: p}
		if err := validateSMTPConfiguration(cfg, false); err != nil {
			t.Fatalf("port %d should be sanitised, not rejected: %v", p, err)
		}
		if cfg.SMTPPort != 587 {
			t.Errorf("port %d not sanitised to 587 default, got %d", p, cfg.SMTPPort)
		}
	}
}

func TestValidateSMTPConfiguration_KeepsValidPort(t *testing.T) {
	t.Parallel()
	cfg := &SMTPConfiguration{Name: "n", SMTPHost: "h", FromEmail: "f@x.com", SMTPPort: 465}
	_ = validateSMTPConfiguration(cfg, false)
	if cfg.SMTPPort != 465 {
		t.Errorf("valid port mutated: %d", cfg.SMTPPort)
	}
}

func TestValidateSMTPConfiguration_SanitisesSecurityType(t *testing.T) {
	t.Parallel()
	cfg := &SMTPConfiguration{Name: "n", SMTPHost: "h", FromEmail: "f@x.com", SecurityType: "garbage"}
	_ = validateSMTPConfiguration(cfg, false)
	if cfg.SecurityType != "STARTTLS" {
		t.Errorf("invalid SecurityType not sanitised to STARTTLS, got %q", cfg.SecurityType)
	}
}

func TestValidateSMTPConfiguration_KeepsValidSecurityType(t *testing.T) {
	t.Parallel()
	for _, s := range []string{"NONE", "SSL", "STARTTLS"} {
		cfg := &SMTPConfiguration{Name: "n", SMTPHost: "h", FromEmail: "f@x.com", SecurityType: s}
		_ = validateSMTPConfiguration(cfg, false)
		if cfg.SecurityType != s {
			t.Errorf("valid SecurityType %q mutated to %q", s, cfg.SecurityType)
		}
	}
}

// ============================================================================
// validateTestEmailRequest -- email validation + default subject/message
// ============================================================================

func TestValidateTestEmailRequest_RequiresToEmail(t *testing.T) {
	t.Parallel()
	err := validateTestEmailRequest(&TestEmailRequest{})
	if vErr, _ := err.(*EmailValidationError); vErr == nil || vErr.Field != "to_email" {
		t.Errorf("missing to_email not caught: %v", err)
	}
}

func TestValidateTestEmailRequest_RejectsInvalidEmail(t *testing.T) {
	t.Parallel()
	err := validateTestEmailRequest(&TestEmailRequest{ToEmail: "not-an-email"})
	if vErr, _ := err.(*EmailValidationError); vErr == nil || vErr.Field != "to_email" {
		t.Errorf("invalid email not caught: %v", err)
	}
}

func TestValidateTestEmailRequest_FillsDefaults(t *testing.T) {
	t.Parallel()
	// Contract: empty subject/message are auto-filled, not rejected.
	req := &TestEmailRequest{ToEmail: "a@x.com"}
	if err := validateTestEmailRequest(req); err != nil {
		t.Fatal(err)
	}
	if req.Subject == "" {
		t.Error("empty Subject should be auto-filled")
	}
	if req.Message == "" {
		t.Error("empty Message should be auto-filled")
	}
}

func TestValidateTestEmailRequest_PreservesUserSubjectAndMessage(t *testing.T) {
	t.Parallel()
	req := &TestEmailRequest{ToEmail: "a@x.com", Subject: "custom", Message: "hi"}
	_ = validateTestEmailRequest(req)
	if req.Subject != "custom" || req.Message != "hi" {
		t.Errorf("user-provided Subject/Message overwritten: %+v", req)
	}
}

// ============================================================================
// validateTemplateEmailRequest
// ============================================================================

func TestValidateTemplateEmailRequest_RequiresTemplateKey(t *testing.T) {
	t.Parallel()
	err := validateTemplateEmailRequest(&TemplateEmailRequest{ToEmail: "a@x.com"})
	if vErr, _ := err.(*EmailValidationError); vErr == nil || vErr.Field != "template_key" {
		t.Errorf("missing template_key not caught: %v", err)
	}
}

func TestValidateTemplateEmailRequest_RequiresToEmail(t *testing.T) {
	t.Parallel()
	err := validateTemplateEmailRequest(&TemplateEmailRequest{TemplateKey: "welcome"})
	if vErr, _ := err.(*EmailValidationError); vErr == nil || vErr.Field != "to_email" {
		t.Errorf("missing to_email not caught: %v", err)
	}
}

func TestValidateTemplateEmailRequest_RejectsInvalidEmail(t *testing.T) {
	t.Parallel()
	err := validateTemplateEmailRequest(&TemplateEmailRequest{TemplateKey: "x", ToEmail: "garbage"})
	if vErr, _ := err.(*EmailValidationError); vErr == nil || vErr.Field != "to_email" {
		t.Errorf("invalid email not caught: %v", err)
	}
}

func TestValidateTemplateEmailRequest_InitialisesNilVariables(t *testing.T) {
	t.Parallel()
	// Contract pin: nil Variables MUST be initialised to an empty map so
	// downstream template-render code can safely do req.Variables["k"] = v.
	req := &TemplateEmailRequest{TemplateKey: "x", ToEmail: "a@x.com", Variables: nil}
	if err := validateTemplateEmailRequest(req); err != nil {
		t.Fatal(err)
	}
	if req.Variables == nil {
		t.Error("nil Variables should be initialised to empty map")
	}
}

// ============================================================================
// validateFrontendEmailConfig -- short-circuits when Enabled=false
// ============================================================================

func TestValidateFrontendEmailConfig_DisabledSkipsAllChecks(t *testing.T) {
	t.Parallel()
	// Contract pin: when disabled, even completely empty config validates --
	// that's how the frontend "soft-disable" workflow stores incomplete drafts.
	cfg := &FrontendEmailConfig{Enabled: false}
	if err := validateFrontendEmailConfig(cfg); err != nil {
		t.Errorf("disabled config should validate even when empty: %v", err)
	}
}

func TestValidateFrontendEmailConfig_EnabledRequiresHost(t *testing.T) {
	t.Parallel()
	cfg := &FrontendEmailConfig{Enabled: true, Username: "u", FromEmail: "f@x.com", Port: 587}
	err := validateFrontendEmailConfig(cfg)
	if vErr, _ := err.(*EmailValidationError); vErr == nil || vErr.Field != "host" {
		t.Errorf("missing host not caught: %v", err)
	}
}

func TestValidateFrontendEmailConfig_EnabledRequiresUsername(t *testing.T) {
	t.Parallel()
	cfg := &FrontendEmailConfig{Enabled: true, Host: "h", FromEmail: "f@x.com", Port: 587}
	err := validateFrontendEmailConfig(cfg)
	if vErr, _ := err.(*EmailValidationError); vErr == nil || vErr.Field != "username" {
		t.Errorf("missing username not caught: %v", err)
	}
}

func TestValidateFrontendEmailConfig_EnabledRequiresFromEmail(t *testing.T) {
	t.Parallel()
	cfg := &FrontendEmailConfig{Enabled: true, Host: "h", Username: "u", Port: 587}
	err := validateFrontendEmailConfig(cfg)
	if vErr, _ := err.(*EmailValidationError); vErr == nil || vErr.Field != "fromEmail" {
		t.Errorf("missing fromEmail not caught: %v", err)
	}
}

func TestValidateFrontendEmailConfig_EnabledRejectsInvalidFromEmail(t *testing.T) {
	t.Parallel()
	cfg := &FrontendEmailConfig{Enabled: true, Host: "h", Username: "u", FromEmail: "garbage", Port: 587}
	err := validateFrontendEmailConfig(cfg)
	if vErr, _ := err.(*EmailValidationError); vErr == nil || vErr.Field != "fromEmail" {
		t.Errorf("invalid fromEmail not caught: %v", err)
	}
}

func TestValidateFrontendEmailConfig_EnabledRejectsInvalidPort(t *testing.T) {
	t.Parallel()
	for _, p := range []int{-1, 0, 99999} {
		cfg := &FrontendEmailConfig{Enabled: true, Host: "h", Username: "u", FromEmail: "f@x.com", Port: p}
		err := validateFrontendEmailConfig(cfg)
		if vErr, _ := err.(*EmailValidationError); vErr == nil || vErr.Field != "port" {
			t.Errorf("port %d: invalid not caught: %v", p, err)
		}
	}
}

func TestValidateFrontendEmailConfig_EnabledHappy(t *testing.T) {
	t.Parallel()
	cfg := &FrontendEmailConfig{
		Enabled: true, Host: "smtp.example.com", Username: "alice",
		FromEmail: "alice@example.com", Port: 587,
	}
	if err := validateFrontendEmailConfig(cfg); err != nil {
		t.Errorf("happy path failed: %v", err)
	}
}

// ============================================================================
// isValidEmail -- length boundaries + structural checks
// ============================================================================

func TestIsValidEmail(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in   string
		want bool
	}{
		// Happy paths
		{"a@b.c", true},
		{"alice@example.com", true},
		{"x.y+tag@sub.example.co.uk", true},
		// Length boundaries
		{"a@b.", false}, // 4 chars < 5
		{strings.Repeat("a", 250) + "@b.c", false}, // > 254 chars
		// Structural: @ symbol
		{"no-at-symbol", false},
		{"@nolocal.com", false},
		{"trailing-at@", false},
		// Local part length
		{strings.Repeat("a", 65) + "@b.c", false}, // local > 64
		// Domain length
		{"a@" + strings.Repeat("b", 251) + ".c", false}, // domain >253
		// Domain must contain a dot
		{"a@nodotdomain", false},
		// Empty local
		{"@b.c", false},
		// Empty domain after @
		{"a@", false},
	}
	for _, c := range cases {
		got := isValidEmail(c.in)
		if got != c.want {
			t.Errorf("isValidEmail(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

// ============================================================================
// convertEncryptionType + convertSecurityTypeToFrontend (round-trip)
// ============================================================================

func TestConvertEncryptionType(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"tls":      "STARTTLS",
		"TLS":      "STARTTLS",
		"starttls": "STARTTLS",
		"ssl":      "SSL",
		"SSL":      "SSL",
		"none":     "NONE",
		"NONE":     "NONE",
		"unknown":  "STARTTLS", // default branch
		"":         "STARTTLS",
	}
	for in, want := range cases {
		got := convertEncryptionType(in)
		if got != want {
			t.Errorf("convertEncryptionType(%q) = %q want %q", in, got, want)
		}
	}
}

func TestConvertSecurityTypeToFrontend(t *testing.T) {
	t.Parallel()
	// Special case: STARTTLS maps to "TLS" for legacy frontend compatibility.
	if got := convertSecurityTypeToFrontend("STARTTLS"); got != "TLS" {
		t.Errorf("STARTTLS should map to TLS, got %q", got)
	}
	// Other types are just lowercased pass-through.
	if got := convertSecurityTypeToFrontend("SSL"); got != "ssl" {
		t.Errorf("SSL -> %q want ssl", got)
	}
	if got := convertSecurityTypeToFrontend("NONE"); got != "none" {
		t.Errorf("NONE -> %q want none", got)
	}
}

// ============================================================================
// EmailBusinessLogic -- 2 trivially-testable funcs from email_business_logic.go
// ============================================================================

func TestNewEmailBusinessLogic(t *testing.T) {
	t.Parallel()
	// Even with nil EmailService, the constructor must not panic.
	ebl := NewEmailBusinessLogic(nil)
	if ebl == nil {
		t.Fatal("constructor returned nil")
	}
	if ebl.emailService != nil {
		t.Error("emailService should be nil (we passed nil in)")
	}
}

func TestEmailBusinessLogic_findTargetConfigForUpdate_PrefersDefault(t *testing.T) {
	t.Parallel()
	ebl := NewEmailBusinessLogic(nil)
	configs := []*SMTPConfiguration{
		{ID: "1", Name: "Other"},
		{ID: "2", Name: "Special", IsDefault: true},
		{ID: "3", Name: "Default SMTP"},
	}
	got := ebl.findTargetConfigForUpdate(configs)
	if got == nil || got.ID != "2" {
		t.Errorf("expected IsDefault config (id=2), got %+v", got)
	}
}

func TestEmailBusinessLogic_findTargetConfigForUpdate_FallsBackToNamedDefault(t *testing.T) {
	t.Parallel()
	ebl := NewEmailBusinessLogic(nil)
	configs := []*SMTPConfiguration{
		{ID: "1", Name: "Other"},
		{ID: "2", Name: "Default SMTP"}, // not IsDefault, but named match
	}
	got := ebl.findTargetConfigForUpdate(configs)
	if got == nil || got.ID != "2" {
		t.Errorf("expected name-match 'Default SMTP' (id=2), got %+v", got)
	}
}

func TestEmailBusinessLogic_findTargetConfigForUpdate_FallsBackToFirst(t *testing.T) {
	t.Parallel()
	ebl := NewEmailBusinessLogic(nil)
	configs := []*SMTPConfiguration{
		{ID: "first", Name: "A"},
		{ID: "second", Name: "B"},
	}
	got := ebl.findTargetConfigForUpdate(configs)
	if got == nil || got.ID != "first" {
		t.Errorf("expected first config, got %+v", got)
	}
}

func TestEmailBusinessLogic_findTargetConfigForUpdate_EmptyReturnsNil(t *testing.T) {
	t.Parallel()
	ebl := NewEmailBusinessLogic(nil)
	if got := ebl.findTargetConfigForUpdate([]*SMTPConfiguration{}); got != nil {
		t.Errorf("empty slice should return nil, got %+v", got)
	}
	if got := ebl.findTargetConfigForUpdate(nil); got != nil {
		t.Errorf("nil slice should return nil, got %+v", got)
	}
}
