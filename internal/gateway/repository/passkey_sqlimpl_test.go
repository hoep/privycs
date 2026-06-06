package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestPasskeySQL_ListUserPasskeysRows verifies the per-user passkey reader.
func TestPasskeySQL_ListUserPasskeysRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM user_passkeys\s+WHERE user_id = \$1`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"credential_id", "public_key", "aaguid", "sign_count"}).
			AddRow("cred", []byte("PUBKEY"), "aaguid", int64(5)))

	rows, err := NewPasskeySQL(db).ListUserPasskeysRows(context.Background(), "u1")
	if err != nil {
		t.Fatalf("ListUserPasskeysRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPasskeySQL_InsertPasskey verifies the 6-param credential insert.
func TestPasskeySQL_InsertPasskey(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO user_passkeys`).
		WithArgs("u1", "cred", []byte("PUBKEY"), "MacBook", nil, uint32(0)).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = NewPasskeySQL(db).InsertPasskey(context.Background(),
		"u1", "cred", []byte("PUBKEY"), "MacBook", nil, uint32(0))
	if err != nil {
		t.Fatalf("InsertPasskey: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPasskeySQL_UpdatePasskeySignCount verifies the post-auth sign_count write.
func TestPasskeySQL_UpdatePasskeySignCount(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE user_passkeys SET sign_count = \$1 WHERE credential_id = \$2`).
		WithArgs(uint32(6), "cred").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewPasskeySQL(db).UpdatePasskeySignCount(context.Background(), 6, "cred"); err != nil {
		t.Fatalf("UpdatePasskeySignCount: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
