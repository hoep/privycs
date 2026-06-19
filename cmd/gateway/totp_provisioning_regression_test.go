package main

import (
	"context"
	"net/url"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

// TestTOTPProvisioningAlgorithmMatchesValidator is a SECURITY regression guard.
//
// The bug it pins: GenerateTOTPSecret provisioned the otpauth QR with
// Algorithm=SHA256 while ValidateTOTPCode / VerifyTOTPSetup verify with
// totp.Validate(), whose algorithm is HMAC-SHA1. A standards-compliant
// authenticator app that honours the QR's algorithm therefore produced SHA256
// codes the server rejected, breaking 2FA setup and login. (It only "worked"
// for apps that ignore the algorithm parameter and always use SHA1.)
//
// The contract: the otpauth URL the QR encodes MUST advertise SHA1 — the same
// algorithm totp.Validate() uses. If GenerateTOTPSecret's Algorithm is ever
// changed back to SHA256 (or anything the verifier doesn't use), this fails.
func TestTOTPProvisioningAlgorithmMatchesValidator(t *testing.T) {
	svc, mock := newTOTPServiceForTest(t)
	mock.ExpectExec(`INSERT INTO user_totp_secrets`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	sec, err := svc.GenerateTOTPSecret(context.Background(), "user-1", "alice@example.com")
	if err != nil {
		t.Fatalf("GenerateTOTPSecret: %v", err)
	}

	u, err := url.Parse(sec.OTPAuthURL)
	if err != nil {
		t.Fatalf("parse otpauth url %q: %v", sec.OTPAuthURL, err)
	}
	// The QR must tell the authenticator to use SHA1 (the verifier's algorithm).
	if alg := u.Query().Get("algorithm"); alg != "SHA1" {
		t.Errorf("SECURITY REGRESSION: otpauth algorithm = %q, want SHA1 (must match totp.Validate, the server's verifier)", alg)
	}

	// And prove the alignment at the library level the server actually uses:
	// a code emitted under SHA1 (what a compliant app now produces) verifies,
	// while a SHA256 code does NOT -- which is exactly why provisioning must be
	// SHA1.
	secret := u.Query().Get("secret")
	if secret == "" {
		t.Fatal("otpauth url missing secret parameter")
	}
	now := time.Now()
	sha1Code, err := totp.GenerateCodeCustom(secret, now, totp.ValidateOpts{
		Period: 30, Skew: 0, Digits: otp.DigitsSix, Algorithm: otp.AlgorithmSHA1,
	})
	if err != nil {
		t.Fatalf("GenerateCodeCustom SHA1: %v", err)
	}
	if !totp.Validate(sha1Code, secret) {
		t.Error("a SHA1 code must verify against the server's totp.Validate()")
	}
	sha256Code, err := totp.GenerateCodeCustom(secret, now, totp.ValidateOpts{
		Period: 30, Skew: 0, Digits: otp.DigitsSix, Algorithm: otp.AlgorithmSHA256,
	})
	if err != nil {
		t.Fatalf("GenerateCodeCustom SHA256: %v", err)
	}
	if sha1Code != sha256Code && totp.Validate(sha256Code, secret) {
		t.Error("a SHA256 code must NOT verify (server is SHA1) -- provisioning must therefore be SHA1")
	}
}
