package main

import (
	"context"
	"database/sql"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"

	"github.com/hoep/privycs/pkg/testutil"
)

func newInitializedAuthManager(t *testing.T) (*AuthManager, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	am := NewAuthManager(func() *sql.DB { return db })
	am.initialized = true
	return am, mock
}

func TestRevokeSessionsIfJWTSecretChanged_FirstStartOnlyRecords(t *testing.T) {
	am, mock := newInitializedAuthManager(t)
	mock.ExpectQuery(`SELECT value FROM system_config WHERE key`).WithArgs(jwtSecretFingerprintKey).WillReturnError(sql.ErrNoRows)
	mock.ExpectExec(`INSERT INTO system_config`).WithArgs(jwtSecretFingerprintKey, jwtSecretFingerprint("s1")).WillReturnResult(sqlmock.NewResult(0, 1))

	am.revokeSessionsIfJWTSecretChanged(context.Background(), "s1")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestRevokeSessionsIfJWTSecretChanged_SameSecretKeepsSessions(t *testing.T) {
	am, mock := newInitializedAuthManager(t)
	mock.ExpectQuery(`SELECT value FROM system_config WHERE key`).WithArgs(jwtSecretFingerprintKey).
		WillReturnRows(sqlmock.NewRows([]string{"value"}).AddRow(jwtSecretFingerprint("s1")))

	am.revokeSessionsIfJWTSecretChanged(context.Background(), "s1")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("a restart with the same secret must not touch sessions: %v", err)
	}
}

func TestRevokeSessionsIfJWTSecretChanged_NewSecretRevokes(t *testing.T) {
	am, mock := newInitializedAuthManager(t)
	mock.ExpectQuery(`SELECT value FROM system_config WHERE key`).WithArgs(jwtSecretFingerprintKey).
		WillReturnRows(sqlmock.NewRows([]string{"value"}).AddRow(jwtSecretFingerprint("old")))
	mock.ExpectExec(`UPDATE user_sessions`).WillReturnResult(sqlmock.NewResult(0, 3))
	mock.ExpectExec(`INSERT INTO system_config`).WithArgs(jwtSecretFingerprintKey, jwtSecretFingerprint("new")).WillReturnResult(sqlmock.NewResult(0, 1))

	am.revokeSessionsIfJWTSecretChanged(context.Background(), "new")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestJWTSecretFingerprint_IsNotTheSecret(t *testing.T) {
	fp := jwtSecretFingerprint("a-secret")
	if len(fp) != 64 || fp == "a-secret" || fp != jwtSecretFingerprint("a-secret") || fp == jwtSecretFingerprint("b-secret") {
		t.Fatalf("unexpected fingerprint %q", fp)
	}
}
