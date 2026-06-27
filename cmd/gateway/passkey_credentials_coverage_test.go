package main

// Coverage tests for cmd/gateway/passkey_credentials.go -- the WebAuthn passkey
// storage / retrieval helpers on PasskeyService. All DB access is driven through
// sqlmock; no real database or network is touched. Each helper is exercised on
// its happy path plus the query/exec-error and not-found branches.
//
// Names are prefixed pkcCov to stay unique and avoid colliding with the
// existing newSQLMockDBManager / covWithClaims / newHandlerCovGateway helpers.

import (
	"context"
	"database/sql"
	"encoding/base64"
	"math"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/go-webauthn/webauthn/webauthn"
)

// pkcCovCredential builds a *webauthn.Credential for the store helper tests.
func pkcCovCredential(id, pubKey, aaguid []byte, signCount uint32) *webauthn.Credential {
	return &webauthn.Credential{
		ID:        id,
		PublicKey: pubKey,
		Authenticator: webauthn.Authenticator{
			AAGUID:    aaguid,
			SignCount: signCount,
		},
	}
}

// pkcCovService builds a PasskeyService whose gateway.connectionPool resolves to
// the supplied mocked *sql.DB. The webAuthn field is left nil: none of the
// credential storage helpers under test touch it.
func pkcCovService(t *testing.T) (*PasskeyService, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	pool := &ConnectionPoolManager{currentDB: db}
	g := &Gateway{
		dbManager:      &DatabaseManager{connectionPool: pool},
		connectionPool: pool,
	}
	return &PasskeyService{gateway: g}, mock
}

// pkcCovUserPasskeyRows mirrors the 4-column projection of ListUserPasskeysRows.
var pkcCovUserPasskeyRows = []string{"credential_id", "public_key", "aaguid", "sign_count"}

// --- safeInt64ToUint32 -----------------------------------------------------

func TestPkcCovSafeInt64ToUint32(t *testing.T) {
	t.Parallel()

	if v, err := safeInt64ToUint32(42); err != nil || v != 42 {
		t.Fatalf("happy: got v=%d err=%v", v, err)
	}
	if _, err := safeInt64ToUint32(-1); err == nil {
		t.Error("negative value should error")
	}
	if _, err := safeInt64ToUint32(int64(math.MaxUint32) + 1); err == nil {
		t.Error("overflow value should error")
	}
}

// --- GetUserCredentials ----------------------------------------------------

func TestPkcCovGetUserCredentialsHappy(t *testing.T) {
	ps, mock := pkcCovService(t)

	// Two rows: the first with a valid base64url credential id + AAGUID, the
	// second with a credential id that fails base64 decode (continue branch).
	validCredID := base64.URLEncoding.EncodeToString([]byte("credential-bytes"))
	mock.ExpectQuery(`FROM user_passkeys`).
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows(pkcCovUserPasskeyRows).
			AddRow(validCredID, []byte("PUBKEY"), "00000000-0000-0000-0000-000000000000", int64(7)).
			AddRow("!!!not-base64!!!", []byte("PUBKEY2"), sql.NullString{}, int64(0)))

	creds, err := ps.GetUserCredentials(context.Background(), "user-1")
	if err != nil {
		t.Fatalf("GetUserCredentials: %v", err)
	}
	if len(creds) != 1 {
		t.Fatalf("want 1 decodable credential, got %d", len(creds))
	}
	if creds[0].Authenticator.SignCount != 7 {
		t.Errorf("sign count: want 7, got %d", creds[0].Authenticator.SignCount)
	}
	if creds[0].AttestationType != "none" {
		t.Errorf("attestation type: want none, got %q", creds[0].AttestationType)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestPkcCovGetUserCredentialsQueryError(t *testing.T) {
	ps, mock := pkcCovService(t)
	mock.ExpectQuery(`FROM user_passkeys`).
		WithArgs("user-1").
		WillReturnError(sqlmock.ErrCancelled)

	creds, err := ps.GetUserCredentials(context.Background(), "user-1")
	if err == nil {
		t.Fatal("expected error on query failure")
	}
	if creds != nil {
		t.Errorf("want nil credentials on error, got %v", creds)
	}
}

func TestPkcCovGetUserCredentialsBadSignCountSkipped(t *testing.T) {
	ps, mock := pkcCovService(t)
	validCredID := base64.URLEncoding.EncodeToString([]byte("cred"))
	// Negative sign count -> safeInt64ToUint32 errors -> row skipped.
	mock.ExpectQuery(`FROM user_passkeys`).
		WithArgs("user-2").
		WillReturnRows(sqlmock.NewRows(pkcCovUserPasskeyRows).
			AddRow(validCredID, []byte("PUBKEY"), sql.NullString{}, int64(-5)))

	creds, err := ps.GetUserCredentials(context.Background(), "user-2")
	if err != nil {
		t.Fatalf("GetUserCredentials: %v", err)
	}
	if len(creds) != 0 {
		t.Errorf("row with bad sign count should be skipped, got %d", len(creds))
	}
}

// --- storeCredential -------------------------------------------------------

func TestPkcCovStoreCredentialHappy(t *testing.T) {
	ps, mock := pkcCovService(t)

	// 16-byte AAGUID -> stored as a non-nil uuid string argument.
	aaguid := make([]byte, 16)
	cred := pkcCovCredential([]byte("cred-id"), []byte("PUBKEY"), aaguid, 0)

	mock.ExpectExec(`INSERT INTO user_passkeys`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := ps.storeCredential(context.Background(), "user-1", cred, "MacBook"); err != nil {
		t.Fatalf("storeCredential: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestPkcCovStoreCredentialExecError(t *testing.T) {
	ps, mock := pkcCovService(t)
	cred := pkcCovCredential([]byte("cred-id"), []byte("PUBKEY"), nil, 0)
	mock.ExpectExec(`INSERT INTO user_passkeys`).
		WillReturnError(sqlmock.ErrCancelled)

	if err := ps.storeCredential(context.Background(), "user-1", cred, "MacBook"); err == nil {
		t.Fatal("expected error on insert failure")
	}
}

// --- updateCredentialSignCount ---------------------------------------------

func TestPkcCovUpdateCredentialSignCountHappy(t *testing.T) {
	ps, mock := pkcCovService(t)
	mock.ExpectExec(`UPDATE user_passkeys SET sign_count`).
		WithArgs(uint32(9), "cred-id").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := ps.updateCredentialSignCount(context.Background(), "cred-id", 9); err != nil {
		t.Fatalf("updateCredentialSignCount: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestPkcCovUpdateCredentialSignCountError(t *testing.T) {
	ps, mock := pkcCovService(t)
	mock.ExpectExec(`UPDATE user_passkeys SET sign_count`).
		WillReturnError(sqlmock.ErrCancelled)

	if err := ps.updateCredentialSignCount(context.Background(), "cred-id", 9); err == nil {
		t.Fatal("expected error on update failure")
	}
}

// --- updateCredentialLastUsed ----------------------------------------------

func TestPkcCovUpdateCredentialLastUsedHappy(t *testing.T) {
	ps, mock := pkcCovService(t)
	mock.ExpectExec(`UPDATE user_passkeys SET last_used`).
		WithArgs("cred-id").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := ps.updateCredentialLastUsed(context.Background(), "cred-id"); err != nil {
		t.Fatalf("updateCredentialLastUsed: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestPkcCovUpdateCredentialLastUsedError(t *testing.T) {
	ps, mock := pkcCovService(t)
	mock.ExpectExec(`UPDATE user_passkeys SET last_used`).
		WillReturnError(sqlmock.ErrCancelled)

	if err := ps.updateCredentialLastUsed(context.Background(), "cred-id"); err == nil {
		t.Fatal("expected error on update failure")
	}
}

// --- getUserByCredentialID / GetUserByCredentialID -------------------------

// pkcCovUserJoinRows mirrors the 13-column projection of
// GetUserByPasskeyCredentialRow (6 passkey cols + 7 user cols).
var pkcCovUserJoinRows = []string{
	"user_id", "credential_id", "public_key", "aaguid", "sign_count", "name",
	"id", "email", "first_name", "last_name", "role", "created_at", "updated_at",
}

func TestPkcCovGetUserByCredentialIDHappy(t *testing.T) {
	ps, mock := pkcCovService(t)
	now := time.Now().Truncate(time.Second)
	// Credential id length % 4 == 2 -> exercises the "==" padding branch.
	credID := "ab"
	storedCredID := base64.URLEncoding.EncodeToString([]byte("stored"))

	mock.ExpectQuery(`FROM user_passkeys up\s+JOIN users u`).
		WithArgs(credID, credID+"==").
		WillReturnRows(sqlmock.NewRows(pkcCovUserJoinRows).AddRow(
			"user-1", storedCredID, []byte("PUBKEY"), "aaguid-bytes", int64(3), "MacBook",
			"user-1", "a@b.c", "First", "Last", "admin", now, now,
		))

	user, err := ps.GetUserByCredentialID(context.Background(), credID)
	if err != nil {
		t.Fatalf("GetUserByCredentialID: %v", err)
	}
	if user == nil || user.ID != "user-1" || user.Email != "a@b.c" {
		t.Fatalf("unexpected user: %+v", user)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestPkcCovGetUserByCredentialIDNotFound(t *testing.T) {
	ps, mock := pkcCovService(t)
	// Length % 4 == 3 -> exercises the single "=" padding branch.
	credID := "abc"
	mock.ExpectQuery(`FROM user_passkeys up\s+JOIN users u`).
		WithArgs(credID, credID+"=").
		WillReturnError(sql.ErrNoRows)

	user, _, err := ps.getUserByCredentialID(context.Background(), credID)
	if err == nil {
		t.Fatal("expected not-found error")
	}
	if user != nil {
		t.Errorf("want nil user on not found, got %+v", user)
	}
}

func TestPkcCovGetUserByCredentialIDQueryError(t *testing.T) {
	ps, mock := pkcCovService(t)
	credID := "abcd" // length % 4 == 0 -> no padding branch.
	mock.ExpectQuery(`FROM user_passkeys up\s+JOIN users u`).
		WithArgs(credID, credID).
		WillReturnError(sqlmock.ErrCancelled)

	_, _, err := ps.getUserByCredentialID(context.Background(), credID)
	if err == nil {
		t.Fatal("expected error on query failure")
	}
}
