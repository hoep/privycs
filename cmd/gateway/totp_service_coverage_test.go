package main

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
	"github.com/pquerna/otp/totp"
)

// newTOTPServiceForCoverageTest wires a TOTPService onto a sqlmock-backed *sql.DB.
func newTOTPServiceForCoverageTest(t *testing.T) (*TOTPService, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return NewTOTPService(func() *sql.DB { return db }), mock
}

// ---- formatManualKey (pure) ----

func TestTOTPCoverage_FormatManualKey(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"":                 "",
		"ABCD":             "ABCD",
		"ABCDEFGH":         "ABCD EFGH",
		"ABCDEFGHIJ":       "ABCD EFGH IJ",
		"ABCDEFGHIJKLMNOP": "ABCD EFGH IJKL MNOP",
	}
	for in, want := range cases {
		if got := formatManualKey(in); got != want {
			t.Errorf("formatManualKey(%q) = %q, want %q", in, got, want)
		}
	}
}

// ---- generateBackupCodes ----

func TestTOTPCoverage_GenerateBackupCodes(t *testing.T) {
	t.Parallel()
	ts := NewTOTPService(func() *sql.DB { return nil })
	codes, err := ts.generateBackupCodes(10)
	if err != nil {
		t.Fatalf("generateBackupCodes returned error: %v", err)
	}
	if len(codes) != 10 {
		t.Fatalf("expected 10 codes, got %d", len(codes))
	}
	for _, c := range codes {
		if len(c) != 8 {
			t.Errorf("backup code %q is not 8 digits", c)
		}
		for _, r := range c {
			if r < '0' || r > '9' {
				t.Errorf("backup code %q contains non-digit", c)
			}
		}
	}
}

func TestTOTPCoverage_GenerateBackupCodes_Zero(t *testing.T) {
	t.Parallel()
	ts := NewTOTPService(func() *sql.DB { return nil })
	codes, err := ts.generateBackupCodes(0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(codes) != 0 {
		t.Errorf("expected empty slice, got %d", len(codes))
	}
}

// ---- GenerateTOTPSecret (full happy path through storeTOTPSecret) ----

func TestTOTPCoverage_GenerateTOTPSecret_Success(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForCoverageTest(t)
	// storeTOTPSecret -> UserSQL.StoreTOTPSecret runs an INSERT ... ON CONFLICT.
	mock.ExpectExec(`INSERT INTO user_totp_secrets`).
		WithArgs("user-1", sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))

	secret, err := ts.GenerateTOTPSecret(context.Background(), "user-1", "person@example.test")
	if err != nil {
		t.Fatalf("GenerateTOTPSecret returned error: %v", err)
	}
	if secret.UserID != "user-1" {
		t.Errorf("UserID = %q, want user-1", secret.UserID)
	}
	if secret.SecretKey == "" {
		t.Error("SecretKey is empty")
	}
	if !strings.HasPrefix(secret.QRCodeURL, "data:image/png;base64,") {
		t.Errorf("QRCodeURL missing data-url prefix: %q", secret.QRCodeURL)
	}
	if !strings.HasPrefix(secret.OTPAuthURL, "otpauth://") {
		t.Errorf("OTPAuthURL = %q, want otpauth scheme", secret.OTPAuthURL)
	}
	if len(secret.BackupCodes) != 10 {
		t.Errorf("expected 10 backup codes, got %d", len(secret.BackupCodes))
	}
	if secret.Verified {
		t.Error("freshly generated secret should not be verified")
	}
	// The generated secret must produce codes the verifier accepts.
	code, err := totp.GenerateCode(secret.SecretKey, time.Now())
	if err != nil {
		t.Fatalf("could not generate code from issued secret: %v", err)
	}
	if !totp.Validate(code, secret.SecretKey) {
		t.Error("issued secret failed to validate its own current code")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestTOTPCoverage_GenerateTOTPSecret_StoreError(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForCoverageTest(t)
	mock.ExpectExec(`INSERT INTO user_totp_secrets`).
		WillReturnError(errors.New("db down"))

	_, err := ts.GenerateTOTPSecret(context.Background(), "user-1", "person@example.test")
	if err == nil {
		t.Fatal("expected error when store fails")
	}
	if !strings.Contains(err.Error(), "failed to store TOTP secret") {
		t.Errorf("error = %v, want store-failure wrap", err)
	}
}

// ---- ValidateTOTPCode ----

func TestTOTPCoverage_ValidateTOTPCode_ValidAndWrong(t *testing.T) {
	t.Parallel()
	// Use a known-good secret and derive the current code from it.
	key, err := totp.Generate(totp.GenerateOpts{Issuer: "Privycs", AccountName: "a@b.test"})
	if err != nil {
		t.Fatalf("setup generate: %v", err)
	}
	secret := key.Secret()
	validCode, err := totp.GenerateCode(secret, time.Now())
	if err != nil {
		t.Fatalf("generate code: %v", err)
	}

	ts, mock := newTOTPServiceForCoverageTest(t)
	// getTOTPSecret -> GetTOTPSecretByVerified(verified=true)
	mock.ExpectQuery(`SELECT secret_key FROM user_totp_secrets`).
		WithArgs("user-1", true).
		WillReturnRows(sqlmock.NewRows([]string{"secret_key"}).AddRow(secret))
	// On success path the service updates last_used.
	mock.ExpectExec(`UPDATE user_totp_secrets SET last_used`).
		WithArgs("user-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	ok, err := ts.ValidateTOTPCode(context.Background(), "user-1", validCode)
	if err != nil {
		t.Fatalf("ValidateTOTPCode returned error: %v", err)
	}
	if !ok {
		t.Error("expected valid code to be accepted")
	}

	// Wrong code: secret looked up again, no last_used update.
	mock.ExpectQuery(`SELECT secret_key FROM user_totp_secrets`).
		WithArgs("user-2", true).
		WillReturnRows(sqlmock.NewRows([]string{"secret_key"}).AddRow(secret))
	ok, err = ts.ValidateTOTPCode(context.Background(), "user-2", "000000")
	if err != nil {
		t.Fatalf("ValidateTOTPCode (wrong) returned error: %v", err)
	}
	if ok {
		t.Error("expected wrong code to be rejected")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestTOTPCoverage_ValidateTOTPCode_NotEnabled(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForCoverageTest(t)
	// sql.ErrNoRows -> getTOTPSecret returns "" -> "TOTP not enabled".
	mock.ExpectQuery(`SELECT secret_key FROM user_totp_secrets`).
		WithArgs("user-x", true).
		WillReturnError(sql.ErrNoRows)

	ok, err := ts.ValidateTOTPCode(context.Background(), "user-x", "123456")
	if ok {
		t.Error("expected rejection when TOTP not enabled")
	}
	if err == nil || !strings.Contains(err.Error(), "TOTP not enabled for user") {
		t.Errorf("error = %v, want not-enabled", err)
	}
}

func TestTOTPCoverage_ValidateTOTPCode_DBError(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForCoverageTest(t)
	mock.ExpectQuery(`SELECT secret_key FROM user_totp_secrets`).
		WithArgs("user-x", true).
		WillReturnError(errors.New("connection reset"))

	_, err := ts.ValidateTOTPCode(context.Background(), "user-x", "123456")
	if err == nil || !strings.Contains(err.Error(), "failed to get TOTP secret") {
		t.Errorf("error = %v, want get-secret failure", err)
	}
}

// ---- VerifyTOTPSetup ----

func TestTOTPCoverage_VerifyTOTPSetup_Success(t *testing.T) {
	t.Parallel()
	key, err := totp.Generate(totp.GenerateOpts{Issuer: "Privycs", AccountName: "c@d.test"})
	if err != nil {
		t.Fatalf("setup generate: %v", err)
	}
	secret := key.Secret()
	code, err := totp.GenerateCode(secret, time.Now())
	if err != nil {
		t.Fatalf("generate code: %v", err)
	}

	ts, mock := newTOTPServiceForCoverageTest(t)
	// getUnverifiedTOTPSecret -> GetTOTPSecretByVerified(verified=false)
	mock.ExpectQuery(`SELECT secret_key FROM user_totp_secrets`).
		WithArgs("user-1", false).
		WillReturnRows(sqlmock.NewRows([]string{"secret_key"}).AddRow(secret))
	// markTOTPVerified transaction.
	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE user_totp_secrets SET verified = true`).
		WithArgs("user-1").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE users SET totp_enabled = true, mfa_enabled = true`).
		WithArgs("user-1").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	ok, err := ts.VerifyTOTPSetup(context.Background(), "user-1", code)
	if err != nil {
		t.Fatalf("VerifyTOTPSetup returned error: %v", err)
	}
	if !ok {
		t.Error("expected setup verification to succeed")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestTOTPCoverage_VerifyTOTPSetup_NoSetup(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForCoverageTest(t)
	mock.ExpectQuery(`SELECT secret_key FROM user_totp_secrets`).
		WithArgs("user-1", false).
		WillReturnError(sql.ErrNoRows)

	ok, err := ts.VerifyTOTPSetup(context.Background(), "user-1", "123456")
	if ok {
		t.Error("expected failure with no setup")
	}
	if err == nil || !strings.Contains(err.Error(), "no TOTP setup found for user") {
		t.Errorf("error = %v, want no-setup", err)
	}
}

func TestTOTPCoverage_VerifyTOTPSetup_WrongCode(t *testing.T) {
	t.Parallel()
	key, err := totp.Generate(totp.GenerateOpts{Issuer: "Privycs", AccountName: "e@f.test"})
	if err != nil {
		t.Fatalf("setup generate: %v", err)
	}
	ts, mock := newTOTPServiceForCoverageTest(t)
	mock.ExpectQuery(`SELECT secret_key FROM user_totp_secrets`).
		WithArgs("user-1", false).
		WillReturnRows(sqlmock.NewRows([]string{"secret_key"}).AddRow(key.Secret()))
	// No transaction expected because the code is invalid.
	ok, err := ts.VerifyTOTPSetup(context.Background(), "user-1", "000000")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ok {
		t.Error("expected wrong code to be rejected")
	}
}

// ---- ValidateBackupCode ----

func TestTOTPCoverage_ValidateBackupCode_Match(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForCoverageTest(t)
	// getBackupCodes -> ListTOTPBackupCodes
	mock.ExpectQuery(`SELECT unnest\(backup_codes\) FROM user_totp_secrets`).
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows([]string{"unnest"}).
			AddRow("11112222").AddRow("33334444"))
	// removeUsedBackupCode re-reads the codes...
	mock.ExpectQuery(`SELECT unnest\(backup_codes\) FROM user_totp_secrets`).
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows([]string{"unnest"}).
			AddRow("11112222").AddRow("33334444"))
	// ...then updates the remaining set.
	mock.ExpectExec(`UPDATE user_totp_secrets SET backup_codes`).
		WithArgs("{33334444}", "user-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	ok, err := ts.ValidateBackupCode(context.Background(), "user-1", " 11112222 ")
	if err != nil {
		t.Fatalf("ValidateBackupCode returned error: %v", err)
	}
	if !ok {
		t.Error("expected matching backup code to be accepted")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestTOTPCoverage_ValidateBackupCode_NoMatch(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForCoverageTest(t)
	mock.ExpectQuery(`SELECT unnest\(backup_codes\) FROM user_totp_secrets`).
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows([]string{"unnest"}).AddRow("99998888"))

	ok, err := ts.ValidateBackupCode(context.Background(), "user-1", "00001111")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ok {
		t.Error("expected non-matching backup code to be rejected")
	}
}

func TestTOTPCoverage_ValidateBackupCode_DBError(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForCoverageTest(t)
	mock.ExpectQuery(`SELECT unnest\(backup_codes\) FROM user_totp_secrets`).
		WithArgs("user-1").
		WillReturnError(errors.New("query failed"))

	_, err := ts.ValidateBackupCode(context.Background(), "user-1", "00001111")
	if err == nil || !strings.Contains(err.Error(), "failed to get backup codes") {
		t.Errorf("error = %v, want get-backup-codes failure", err)
	}
}

// ---- GetTOTPStatus ----

func TestTOTPCoverage_GetTOTPStatus_Success(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForCoverageTest(t)
	mock.ExpectQuery(`SELECT totp_enabled, mfa_enabled FROM users`).
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows([]string{"totp_enabled", "mfa_enabled"}).AddRow(true, true))

	totpEnabled, mfaEnabled, err := ts.GetTOTPStatus(context.Background(), "user-1")
	if err != nil {
		t.Fatalf("GetTOTPStatus returned error: %v", err)
	}
	if !totpEnabled || !mfaEnabled {
		t.Errorf("got totp=%v mfa=%v, want both true", totpEnabled, mfaEnabled)
	}
}

func TestTOTPCoverage_GetTOTPStatus_Error(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForCoverageTest(t)
	mock.ExpectQuery(`SELECT totp_enabled, mfa_enabled FROM users`).
		WithArgs("user-1").
		WillReturnError(errors.New("no such user"))

	_, _, err := ts.GetTOTPStatus(context.Background(), "user-1")
	if err == nil || !strings.Contains(err.Error(), "failed to get TOTP status") {
		t.Errorf("error = %v, want status failure", err)
	}
}

// ---- DisableTOTP ----

func TestTOTPCoverage_DisableTOTP_NoOtherMFA(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForCoverageTest(t)
	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM user_totp_secrets WHERE user_id`).
		WithArgs("user-1").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE users SET totp_enabled = false`).
		WithArgs("user-1").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`SELECT passkey_enabled FROM users`).
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows([]string{"passkey_enabled"}).AddRow(false))
	mock.ExpectExec(`UPDATE users SET mfa_enabled = false`).
		WithArgs("user-1").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	if err := ts.DisableTOTP(context.Background(), "user-1"); err != nil {
		t.Fatalf("DisableTOTP returned error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestTOTPCoverage_DisableTOTP_PasskeyStillEnabled(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForCoverageTest(t)
	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM user_totp_secrets WHERE user_id`).
		WithArgs("user-1").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE users SET totp_enabled = false`).
		WithArgs("user-1").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`SELECT passkey_enabled FROM users`).
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows([]string{"passkey_enabled"}).AddRow(true))
	// mfa_enabled is NOT touched because a passkey remains.
	mock.ExpectCommit()

	if err := ts.DisableTOTP(context.Background(), "user-1"); err != nil {
		t.Fatalf("DisableTOTP returned error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestTOTPCoverage_DisableTOTP_DeleteError(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForCoverageTest(t)
	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM user_totp_secrets WHERE user_id`).
		WithArgs("user-1").WillReturnError(errors.New("delete failed"))
	mock.ExpectRollback()

	err := ts.DisableTOTP(context.Background(), "user-1")
	if err == nil || !strings.Contains(err.Error(), "failed to delete TOTP secret") {
		t.Errorf("error = %v, want delete failure", err)
	}
}
