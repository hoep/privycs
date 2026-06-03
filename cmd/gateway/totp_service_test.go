package main

// Tests for totp_service.go. All 16 funcs were 0%%.
// GenerateTOTPSecret + Validate* use external libraries (pquerna/otp,
// go-qrcode) — those happy paths are tested. The remaining funcs are
// thin DB wrappers around user_totp_secrets and users tables.

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

func newTOTPServiceForTest(t *testing.T) (*TOTPService, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return NewTOTPService(func() *sql.DB { return db }), mock
}

// ============================================================================
// Pure helper: formatManualKey
// ============================================================================

func TestFormatManualKey(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in, want string
	}{
		{"ABCD", "ABCD"},
		{"ABCDEFGH", "ABCD EFGH"},
		{"ABCDEFGHIJKLMNOP", "ABCD EFGH IJKL MNOP"},
		{"ABC", "ABC"},
		{"", ""},
	}
	for _, c := range cases {
		if got := formatManualKey(c.in); got != c.want {
			t.Errorf("formatManualKey(%q) = %q want %q", c.in, got, c.want)
		}
	}
}

// ============================================================================
// generateBackupCodes -- pure function, no DB
// ============================================================================

func TestTOTPService_generateBackupCodes(t *testing.T) {
	t.Parallel()
	ts, _ := newTOTPServiceForTest(t)
	codes, err := ts.generateBackupCodes(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(codes) != 10 {
		t.Fatalf("want 10 codes, got %d", len(codes))
	}
	// Each code is 8 digits.
	for _, c := range codes {
		if len(c) != 8 {
			t.Errorf("code %q is not 8 chars", c)
		}
		for _, ch := range c {
			if ch < '0' || ch > '9' {
				t.Errorf("code %q has non-digit", c)
			}
		}
	}
	// Codes should be (statistically) unique.
	seen := map[string]bool{}
	for _, c := range codes {
		if seen[c] {
			t.Errorf("duplicate code %q (extremely unlikely with crypto/rand)", c)
		}
		seen[c] = true
	}
}

// ============================================================================
// GenerateTOTPSecret -- exercises external OTP + QR library + storeTOTPSecret
// ============================================================================

func TestTOTPService_GenerateTOTPSecret_Happy(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForTest(t)
	// storeTOTPSecret fires an UPSERT
	mock.ExpectExec(`INSERT INTO user_totp_secrets.*ON CONFLICT \(user_id\)`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	got, err := ts.GenerateTOTPSecret(context.Background(), "user-1", "alice@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if got.UserID != "user-1" {
		t.Errorf("UserID = %q", got.UserID)
	}
	if !strings.HasPrefix(got.QRCodeURL, "data:image/png;base64,") {
		t.Errorf("QRCodeURL prefix wrong: %q", got.QRCodeURL[:30])
	}
	if len(got.BackupCodes) != 10 {
		t.Errorf("backup codes len = %d", len(got.BackupCodes))
	}
	if got.SecretKey == "" {
		t.Error("SecretKey empty")
	}
	if got.ManualKey == "" {
		t.Error("ManualKey empty")
	}
	if got.Verified {
		t.Error("Verified should be false for fresh secret")
	}
}

func TestTOTPService_GenerateTOTPSecret_StoreError(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForTest(t)
	mock.ExpectExec(`INSERT INTO user_totp_secrets`).WillReturnError(errors.New("boom"))
	if _, err := ts.GenerateTOTPSecret(context.Background(), "u", "e@x"); err == nil {
		t.Fatal("expected store error to propagate")
	}
}

// ============================================================================
// ValidateTOTPCode
// ============================================================================

func TestTOTPService_ValidateTOTPCode_NoSecret(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForTest(t)
	// getTOTPSecret returns empty (ErrNoRows -> "") -> 'TOTP not enabled' error.
	mock.ExpectQuery(`SELECT secret_key FROM user_totp_secrets WHERE user_id = \$1 AND verified = \$2`).
		WithArgs("u", true).
		WillReturnError(sql.ErrNoRows)
	ok, err := ts.ValidateTOTPCode(context.Background(), "u", "123456")
	if err == nil {
		t.Fatal("expected 'TOTP not enabled' error")
	}
	if ok {
		t.Error("expected ok=false")
	}
}

func TestTOTPService_ValidateTOTPCode_DBError(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForTest(t)
	mock.ExpectQuery(`FROM user_totp_secrets`).WillReturnError(errors.New("boom"))
	if _, err := ts.ValidateTOTPCode(context.Background(), "u", "123456"); err == nil {
		t.Fatal("expected DB error")
	}
}

func TestTOTPService_ValidateTOTPCode_BadCode(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForTest(t)
	// Provide a valid base32 secret so the totp.Validate call doesn't crash.
	mock.ExpectQuery(`FROM user_totp_secrets`).
		WillReturnRows(sqlmock.NewRows([]string{"secret_key"}).AddRow("JBSWY3DPEHPK3PXP"))
	// Wrong code -> validate returns false, no updateLastUsed expected.
	ok, err := ts.ValidateTOTPCode(context.Background(), "u", "000000")
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Error("expected ok=false for wrong code")
	}
}

// ============================================================================
// VerifyTOTPSetup
// ============================================================================

func TestTOTPService_VerifyTOTPSetup_NoSecret(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForTest(t)
	mock.ExpectQuery(`FROM user_totp_secrets WHERE user_id = \$1 AND verified = \$2`).
		WillReturnError(sql.ErrNoRows)
	if _, err := ts.VerifyTOTPSetup(context.Background(), "u", "123456"); err == nil {
		t.Fatal("expected 'no TOTP setup found' error")
	}
}

func TestTOTPService_VerifyTOTPSetup_DBError(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForTest(t)
	mock.ExpectQuery(`FROM user_totp_secrets WHERE.*verified = \$2`).
		WillReturnError(errors.New("boom"))
	if _, err := ts.VerifyTOTPSetup(context.Background(), "u", "123456"); err == nil {
		t.Fatal("expected DB error")
	}
}

func TestTOTPService_VerifyTOTPSetup_BadCode(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForTest(t)
	mock.ExpectQuery(`FROM user_totp_secrets WHERE.*verified = \$2`).
		WillReturnRows(sqlmock.NewRows([]string{"secret_key"}).AddRow("JBSWY3DPEHPK3PXP"))
	// Wrong code -> ok=false, no markTOTPVerified call.
	ok, err := ts.VerifyTOTPSetup(context.Background(), "u", "000000")
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Error("expected ok=false for wrong code")
	}
}

// ============================================================================
// getUnverifiedTOTPSecret -- 3 branches
// ============================================================================

func TestTOTPService_getUnverifiedTOTPSecret_Happy(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForTest(t)
	mock.ExpectQuery(`FROM user_totp_secrets WHERE user_id = \$1 AND verified = \$2`).
		WithArgs("u", false).
		WillReturnRows(sqlmock.NewRows([]string{"secret_key"}).AddRow("MYSECRET"))
	got, err := ts.getUnverifiedTOTPSecret(context.Background(), "u")
	if err != nil {
		t.Fatal(err)
	}
	if got != "MYSECRET" {
		t.Errorf("got = %q", got)
	}
}

func TestTOTPService_getUnverifiedTOTPSecret_NoRows(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForTest(t)
	mock.ExpectQuery(`FROM user_totp_secrets`).WillReturnError(sql.ErrNoRows)
	got, err := ts.getUnverifiedTOTPSecret(context.Background(), "u")
	if err != nil {
		t.Fatal("ErrNoRows must map to nil err + empty string")
	}
	if got != "" {
		t.Errorf("got = %q want empty", got)
	}
}

func TestTOTPService_getUnverifiedTOTPSecret_DBError(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForTest(t)
	mock.ExpectQuery(`FROM user_totp_secrets`).WillReturnError(errors.New("boom"))
	if _, err := ts.getUnverifiedTOTPSecret(context.Background(), "u"); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// ValidateBackupCode
// ============================================================================

func TestTOTPService_ValidateBackupCode_Happy(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForTest(t)
	// getBackupCodes returns 3 codes
	mock.ExpectQuery(`SELECT unnest\(backup_codes\) FROM user_totp_secrets`).
		WithArgs("u").
		WillReturnRows(sqlmock.NewRows([]string{"code"}).
			AddRow("11111111").AddRow("22222222").AddRow("33333333"))
	// Found at index 1 -> removeUsedBackupCode fires:
	//   1. getBackupCodes again to get current set
	mock.ExpectQuery(`SELECT unnest\(backup_codes\)`).
		WithArgs("u").
		WillReturnRows(sqlmock.NewRows([]string{"code"}).
			AddRow("11111111").AddRow("22222222").AddRow("33333333"))
	//   2. UPDATE with the remaining 2 codes
	mock.ExpectExec(`UPDATE user_totp_secrets SET backup_codes`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	ok, err := ts.ValidateBackupCode(context.Background(), "u", "22222222")
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Error("expected ok=true for matching backup code")
	}
}

func TestTOTPService_ValidateBackupCode_NotFound(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForTest(t)
	mock.ExpectQuery(`SELECT unnest\(backup_codes\)`).
		WillReturnRows(sqlmock.NewRows([]string{"code"}).
			AddRow("11111111"))
	ok, err := ts.ValidateBackupCode(context.Background(), "u", "00000000")
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Error("expected ok=false for unknown code")
	}
}

func TestTOTPService_ValidateBackupCode_DBError(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForTest(t)
	mock.ExpectQuery(`SELECT unnest\(backup_codes\)`).WillReturnError(errors.New("boom"))
	if _, err := ts.ValidateBackupCode(context.Background(), "u", "11111111"); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetTOTPStatus
// ============================================================================

func TestTOTPService_GetTOTPStatus_Happy(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForTest(t)
	mock.ExpectQuery(`SELECT totp_enabled, mfa_enabled FROM users WHERE id = \$1`).
		WithArgs("u").
		WillReturnRows(sqlmock.NewRows([]string{"totp", "mfa"}).AddRow(true, true))
	totp, mfa, err := ts.GetTOTPStatus(context.Background(), "u")
	if err != nil {
		t.Fatal(err)
	}
	if !totp || !mfa {
		t.Errorf("totp=%v mfa=%v want both true", totp, mfa)
	}
}

func TestTOTPService_GetTOTPStatus_DBError(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForTest(t)
	mock.ExpectQuery(`FROM users WHERE id`).WillReturnError(errors.New("boom"))
	if _, _, err := ts.GetTOTPStatus(context.Background(), "u"); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// DisableTOTP -- transaction with 4 statements (DELETE + UPDATE + SELECT + UPDATE)
// ============================================================================

func TestTOTPService_DisableTOTP_HappyNoOtherMFA(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForTest(t)
	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM user_totp_secrets WHERE user_id = \$1`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE users SET totp_enabled = false`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`SELECT passkey_enabled FROM users`).
		WillReturnRows(sqlmock.NewRows([]string{"passkey_enabled"}).AddRow(false))
	// passkey not enabled -> additional UPDATE to disable MFA entirely
	mock.ExpectExec(`UPDATE users SET mfa_enabled = false`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	if err := ts.DisableTOTP(context.Background(), "u"); err != nil {
		t.Fatal(err)
	}
}

func TestTOTPService_DisableTOTP_HappyPasskeyStillEnabled(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForTest(t)
	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM user_totp_secrets`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE users SET totp_enabled = false`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`SELECT passkey_enabled`).
		WillReturnRows(sqlmock.NewRows([]string{"passkey_enabled"}).AddRow(true))
	// passkey enabled -> skip MFA disable, just commit
	mock.ExpectCommit()
	if err := ts.DisableTOTP(context.Background(), "u"); err != nil {
		t.Fatal(err)
	}
}

func TestTOTPService_DisableTOTP_BeginError(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForTest(t)
	mock.ExpectBegin().WillReturnError(errors.New("begin boom"))
	if err := ts.DisableTOTP(context.Background(), "u"); err == nil {
		t.Fatal("expected error")
	}
}

func TestTOTPService_DisableTOTP_DeleteSecretError(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForTest(t)
	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM user_totp_secrets`).WillReturnError(errors.New("boom"))
	mock.ExpectRollback()
	if err := ts.DisableTOTP(context.Background(), "u"); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// storeTOTPSecret + markTOTPVerified + updateLastUsed + removeUsedBackupCode
// (transitively covered by tests above; direct tests for explicit branches)
// ============================================================================

func TestTOTPService_storeTOTPSecret_DBError(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForTest(t)
	mock.ExpectExec(`INSERT INTO user_totp_secrets`).WillReturnError(errors.New("boom"))
	if err := ts.storeTOTPSecret(context.Background(), "u", "secret", []string{"a", "b"}); err == nil {
		t.Fatal("expected error")
	}
}

func TestTOTPService_getTOTPSecret_NoRows(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForTest(t)
	mock.ExpectQuery(`FROM user_totp_secrets WHERE.*verified = \$2`).
		WillReturnError(sql.ErrNoRows)
	got, err := ts.getTOTPSecret(context.Background(), "u")
	if err != nil || got != "" {
		t.Errorf("ErrNoRows -> empty string + nil err; got=%q err=%v", got, err)
	}
}

func TestTOTPService_getBackupCodes_ScanError(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForTest(t)
	// Returning a string-typed column that conflicts with the row.Scan target
	// is hard to construct cleanly; instead, test the query-error path.
	mock.ExpectQuery(`SELECT unnest\(backup_codes\)`).WillReturnError(errors.New("boom"))
	if _, err := ts.getBackupCodes(context.Background(), "u"); err == nil {
		t.Fatal("expected error")
	}
}

func TestTOTPService_markTOTPVerified_Happy(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForTest(t)
	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE user_totp_secrets SET verified = true`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE users SET totp_enabled = true, mfa_enabled = true`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	if err := ts.markTOTPVerified(context.Background(), "u"); err != nil {
		t.Fatal(err)
	}
}

func TestTOTPService_markTOTPVerified_BeginError(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForTest(t)
	mock.ExpectBegin().WillReturnError(errors.New("begin boom"))
	if err := ts.markTOTPVerified(context.Background(), "u"); err == nil {
		t.Fatal("expected error")
	}
}

func TestTOTPService_updateLastUsed_Happy(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForTest(t)
	mock.ExpectExec(`UPDATE user_totp_secrets SET last_used`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := ts.updateLastUsed(context.Background(), "u"); err != nil {
		t.Fatal(err)
	}
}

func TestTOTPService_removeUsedBackupCode_GetCodesError(t *testing.T) {
	t.Parallel()
	ts, mock := newTOTPServiceForTest(t)
	mock.ExpectQuery(`SELECT unnest\(backup_codes\)`).WillReturnError(errors.New("boom"))
	if err := ts.removeUsedBackupCode(context.Background(), "u", 0); err == nil {
		t.Fatal("expected error")
	}
}
