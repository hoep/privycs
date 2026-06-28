//go:build integration

package main

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/lib/pq"
	"github.com/pquerna/otp/totp"
)

// TestFlowMFA drives the TOTP/MFA enrollment + verification critical flow
// end-to-end against a REAL PostgreSQL container (no sqlmock). Every layer below
// the harness is the production handler/service/repository code; the only
// mock-free external dependency is the container DB wired by
// newIntegrationGateway.
//
//  1. SEED USER     -- AuthService.CreateUser INSERTs a real users row (real
//     bcrypt hash). A fresh user has TOTP/MFA disabled and no user_totp_secrets
//     row.
//  2. BEGIN SETUP   -- TOTPService.GenerateTOTPSecret generates a real TOTP
//     secret (pquerna/otp), QR + backup codes, and persists an UNVERIFIED row
//     into user_totp_secrets via the real repository UPSERT. Asserted directly
//     against the DB: row exists, verified = false, 10 backup codes stored, and
//     the users flags are still off (setup is not yet confirmed).
//  3. VERIFY SETUP  -- a VALID current code is generated in-test from the same
//     secret with the SAME library the verifier uses (totp.GenerateCode), and
//     TOTPService.VerifyTOTPSetup confirms it. Asserted against the DB: the
//     secret row flips verified = true and users.totp_enabled / users.mfa_enabled
//     are now both true (real enablement, real transaction commit).
//  4. VALIDATE      -- TOTPService.ValidateTOTPCode accepts a freshly generated
//     valid code against the now-verified secret and bumps last_used in the DB;
//     a wrong code (and a stale code) is rejected without enabling anything.
//  5. STATUS        -- TOTPService.GetTOTPStatus reads the live users flags and
//     reports TOTP + MFA enabled.
//  6. DISABLE       -- TOTPService.DisableTOTP removes the secret row and clears
//     the users flags inside a real transaction; asserted against the DB, and a
//     subsequent ValidateTOTPCode now fails because no secret remains.
func TestFlowMFA(t *testing.T) {
	g, db := newIntegrationGateway(t)
	ctx := context.Background()

	// AuthService + TOTPService both reach the database solely through getDB();
	// wire them to the live container handle.
	cfg := &AuthConfig{
		JWTSecret:          "integration-flow-mfa-secret-key-01234567890",
		TokenExpiry:        24 * time.Hour,
		RefreshTokenExpiry: 7 * 24 * time.Hour,
		BcryptCost:         10, // real bcrypt, low cost keeps the seed fast
		MaxFailedAttempts:  5,
		LockoutDuration:    30 * time.Minute,
		PasswordMinLength:  8,
	}
	as := NewAuthService(g.dbManager.GetDB, cfg)
	ts := NewTOTPService(g.dbManager.GetDB)

	const (
		email    = "flow-mfa@integration.test"
		password = "Sup3rSecret!pw"
	)

	// ---- Step 1: seed a real user -------------------------------------------
	seeded, err := as.CreateUser(ctx, email, password, "admin", "Flow", "Mfa")
	if err != nil {
		t.Fatalf("CreateUser (seed): %v", err)
	}
	if seeded.ID == "" {
		t.Fatalf("seeded user missing id: %+v", seeded)
	}
	// A fresh user has no MFA: flags off, no secret row.
	if totpEnabled, mfaEnabled := mfaFlowReadFlags(t, db, seeded.ID); totpEnabled || mfaEnabled {
		t.Fatalf("fresh user should have TOTP/MFA disabled, got totp=%v mfa=%v", totpEnabled, mfaEnabled)
	}
	if n := mfaFlowSecretRowCount(t, db, seeded.ID); n != 0 {
		t.Fatalf("fresh user should have no user_totp_secrets row, got %d", n)
	}

	// ---- Step 2: begin setup -> real secret persisted, UNVERIFIED -----------
	setup, err := ts.GenerateTOTPSecret(ctx, seeded.ID, email)
	if err != nil {
		t.Fatalf("GenerateTOTPSecret: %v", err)
	}
	if setup.SecretKey == "" {
		t.Fatal("GenerateTOTPSecret returned an empty secret")
	}
	if setup.Verified {
		t.Fatal("a freshly generated secret must not report Verified=true")
	}
	if len(setup.BackupCodes) != 10 {
		t.Fatalf("expected 10 backup codes from setup, got %d", len(setup.BackupCodes))
	}

	// The secret really landed as an UNVERIFIED row, and the stored secret/backup
	// codes match what setup returned.
	var dbSecret string
	var dbVerified bool
	var dbBackupCodes []string
	if err := db.QueryRowContext(ctx,
		`SELECT secret_key, verified, backup_codes FROM user_totp_secrets WHERE user_id = $1`,
		seeded.ID,
	).Scan(&dbSecret, &dbVerified, pq.Array(&dbBackupCodes)); err != nil {
		t.Fatalf("read user_totp_secrets after setup: %v", err)
	}
	if dbSecret != setup.SecretKey {
		t.Fatalf("stored secret mismatch: db=%q setup=%q", dbSecret, setup.SecretKey)
	}
	if dbVerified {
		t.Fatal("secret row must be UNVERIFIED until VerifyTOTPSetup succeeds")
	}
	if len(dbBackupCodes) != 10 {
		t.Fatalf("expected 10 backup codes persisted, got %d", len(dbBackupCodes))
	}
	// Setup must NOT have enabled TOTP/MFA on the user yet.
	if totpEnabled, mfaEnabled := mfaFlowReadFlags(t, db, seeded.ID); totpEnabled || mfaEnabled {
		t.Fatalf("setup must not enable TOTP/MFA before verification, got totp=%v mfa=%v", totpEnabled, mfaEnabled)
	}

	// ---- Step 3: verify setup with a VALID current code ---------------------
	// A wrong code must be rejected and must NOT flip any flags.
	okBad, err := ts.VerifyTOTPSetup(ctx, seeded.ID, "000000")
	if err != nil {
		t.Fatalf("VerifyTOTPSetup (wrong code) returned a hard error: %v", err)
	}
	if okBad {
		t.Fatal("VerifyTOTPSetup must reject a wrong code")
	}
	if totpEnabled, mfaEnabled := mfaFlowReadFlags(t, db, seeded.ID); totpEnabled || mfaEnabled {
		t.Fatalf("rejected verification must not enable TOTP/MFA, got totp=%v mfa=%v", totpEnabled, mfaEnabled)
	}

	// Generate a valid code with the SAME library the verifier uses.
	validCode := mfaFlowValidCode(t, setup.SecretKey)
	okGood, err := ts.VerifyTOTPSetup(ctx, seeded.ID, validCode)
	if err != nil {
		t.Fatalf("VerifyTOTPSetup (valid code): %v", err)
	}
	if !okGood {
		t.Fatal("VerifyTOTPSetup must accept a valid current code")
	}

	// The DB now reflects an enabled, verified TOTP setup.
	if err := db.QueryRowContext(ctx,
		`SELECT verified FROM user_totp_secrets WHERE user_id = $1`, seeded.ID,
	).Scan(&dbVerified); err != nil {
		t.Fatalf("read verified flag after VerifyTOTPSetup: %v", err)
	}
	if !dbVerified {
		t.Fatal("secret row must be verified after a successful VerifyTOTPSetup")
	}
	if totpEnabled, mfaEnabled := mfaFlowReadFlags(t, db, seeded.ID); !totpEnabled || !mfaEnabled {
		t.Fatalf("VerifyTOTPSetup must enable TOTP and MFA, got totp=%v mfa=%v", totpEnabled, mfaEnabled)
	}

	// ---- Step 4: validate codes against the enabled secret ------------------
	validateCode := mfaFlowValidCode(t, setup.SecretKey)
	okValidate, err := ts.ValidateTOTPCode(ctx, seeded.ID, validateCode)
	if err != nil {
		t.Fatalf("ValidateTOTPCode (valid code): %v", err)
	}
	if !okValidate {
		t.Fatal("ValidateTOTPCode must accept a valid current code against the enabled secret")
	}
	// A successful validation bumps last_used in the DB.
	var lastUsed sql.NullTime
	if err := db.QueryRowContext(ctx,
		`SELECT last_used FROM user_totp_secrets WHERE user_id = $1`, seeded.ID,
	).Scan(&lastUsed); err != nil {
		t.Fatalf("read last_used after validation: %v", err)
	}
	if !lastUsed.Valid {
		t.Fatal("ValidateTOTPCode should have set last_used on a successful validation")
	}

	// A wrong code is rejected (no error, ok=false).
	okWrong, err := ts.ValidateTOTPCode(ctx, seeded.ID, "000000")
	if err != nil {
		t.Fatalf("ValidateTOTPCode (wrong code) returned a hard error: %v", err)
	}
	if okWrong {
		t.Fatal("ValidateTOTPCode must reject a wrong code")
	}

	// A stale code (generated for a window 5 minutes in the past) is rejected:
	// proves validation is genuinely time-based and not accepting any 6 digits.
	staleCode, err := totp.GenerateCode(setup.SecretKey, time.Now().Add(-5*time.Minute))
	if err != nil {
		t.Fatalf("generate stale code: %v", err)
	}
	if staleCode != validateCode { // skip the assertion only if they happen to collide
		okStale, err := ts.ValidateTOTPCode(ctx, seeded.ID, staleCode)
		if err != nil {
			t.Fatalf("ValidateTOTPCode (stale code) returned a hard error: %v", err)
		}
		if okStale {
			t.Fatal("ValidateTOTPCode must reject a code from a 5-minute-old time window")
		}
	}

	// ---- Step 5: status reflects the enabled state --------------------------
	totpStatus, mfaStatus, err := ts.GetTOTPStatus(ctx, seeded.ID)
	if err != nil {
		t.Fatalf("GetTOTPStatus: %v", err)
	}
	if !totpStatus || !mfaStatus {
		t.Fatalf("GetTOTPStatus must report TOTP+MFA enabled, got totp=%v mfa=%v", totpStatus, mfaStatus)
	}

	// ---- Step 6: disable -> secret removed, flags cleared -------------------
	if err := ts.DisableTOTP(ctx, seeded.ID); err != nil {
		t.Fatalf("DisableTOTP: %v", err)
	}
	if n := mfaFlowSecretRowCount(t, db, seeded.ID); n != 0 {
		t.Fatalf("DisableTOTP must delete the user_totp_secrets row, still have %d", n)
	}
	if totpEnabled, mfaEnabled := mfaFlowReadFlags(t, db, seeded.ID); totpEnabled || mfaEnabled {
		t.Fatalf("DisableTOTP must clear TOTP+MFA flags, got totp=%v mfa=%v", totpEnabled, mfaEnabled)
	}
	// With no secret remaining, validation must now fail (TOTP not enabled).
	if okAfterDisable, _ := ts.ValidateTOTPCode(ctx, seeded.ID, mfaFlowValidCode(t, setup.SecretKey)); okAfterDisable {
		t.Fatal("ValidateTOTPCode must fail after DisableTOTP removed the secret")
	}
}

// mfaFlowReadFlags reads the live users.totp_enabled / users.mfa_enabled flags.
func mfaFlowReadFlags(t *testing.T, db *sql.DB, userID string) (totpEnabled, mfaEnabled bool) {
	t.Helper()
	if err := db.QueryRowContext(context.Background(),
		`SELECT totp_enabled, mfa_enabled FROM users WHERE id = $1`, userID,
	).Scan(&totpEnabled, &mfaEnabled); err != nil {
		t.Fatalf("read users TOTP/MFA flags: %v", err)
	}
	return totpEnabled, mfaEnabled
}

// mfaFlowSecretRowCount returns the number of user_totp_secrets rows for a user.
func mfaFlowSecretRowCount(t *testing.T, db *sql.DB, userID string) int {
	t.Helper()
	var n int
	if err := db.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM user_totp_secrets WHERE user_id = $1`, userID,
	).Scan(&n); err != nil {
		t.Fatalf("count user_totp_secrets rows: %v", err)
	}
	return n
}

// mfaFlowValidCode produces a TOTP code that is valid for the current time
// window, using the same library (pquerna/otp/totp) and defaults (SHA1, 6
// digits, 30s period) that TOTPService's verifier relies on.
func mfaFlowValidCode(t *testing.T, secret string) string {
	t.Helper()
	code, err := totp.GenerateCode(secret, time.Now())
	if err != nil {
		t.Fatalf("generate valid TOTP code: %v", err)
	}
	return code
}
