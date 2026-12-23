package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestPeerKeyImportSQL_PeerExistsRow verifies the existence check.
func TestPeerKeyImportSQL_PeerExistsRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT EXISTS\(SELECT 1 FROM wireguard_peers WHERE id = \$1\)`).
		WithArgs("p1").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

	var exists bool
	if err := NewPeerKeyImportSQL(db).PeerExistsRow(context.Background(), "p1").Scan(&exists); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if !exists {
		t.Errorf("expected exists=true")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPeerKeyImportSQL_SetPeerImportedKeys verifies the encrypted-key write
// passes blobs through opaquely.
func TestPeerKeyImportSQL_SetPeerImportedKeys(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE wireguard_peers\s+SET\s+private_key_encrypted = \$1,\s+preshared_key_encrypted = COALESCE\(\$2, preshared_key_encrypted\)`).
		WithArgs("ENC_PRIV", "ENC_PSK", "p1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewPeerKeyImportSQL(db).SetPeerImportedKeys(context.Background(), "ENC_PRIV", "ENC_PSK", "p1"); err != nil {
		t.Fatalf("SetPeerImportedKeys: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPeerKeyImportSQL_ClearPeerImportedKeys verifies the NULL-out write.
func TestPeerKeyImportSQL_ClearPeerImportedKeys(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE wireguard_peers\s+SET\s+private_key_encrypted = NULL,\s+updated_at`).
		WithArgs("p1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewPeerKeyImportSQL(db).ClearPeerImportedKeys(context.Background(), "p1"); err != nil {
		t.Fatalf("ClearPeerImportedKeys: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
