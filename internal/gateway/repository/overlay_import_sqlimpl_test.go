package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestOverlayImportSQL_FindOverlayInterfaceByKeyRow verifies the key lookup.
func TestOverlayImportSQL_FindOverlayInterfaceByKeyRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM wireguard_interfaces`).
		WithArgs("PRIVKEY").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(3))

	var id int
	if err := NewOverlayImportSQL(db).FindOverlayInterfaceByKeyRow(context.Background(), "PRIVKEY").Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 3 {
		t.Errorf("got %d, want 3", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOverlayImportSQL_InsertImportedOverlayPeerRow verifies the 9-param peer
// insert returns the new id.
func TestOverlayImportSQL_InsertImportedOverlayPeerRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`INSERT INTO wireguard_peers`).
		WithArgs(3, "PUB", "DE @ host:51820", "host:51820", "10.72.202.193/32", "0.0.0.0/0,::/0", 25, "de", nil).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(88))

	var id int
	err = NewOverlayImportSQL(db).InsertImportedOverlayPeerRow(context.Background(),
		3, "PUB", "DE @ host:51820", "host:51820", "10.72.202.193/32", "0.0.0.0/0,::/0", 25, "de", nil).Scan(&id)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 88 {
		t.Errorf("got %d, want 88", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOverlayImportSQL_SetPeerNamespaceActive verifies the namespace-assign
// write shared by both call sites.
func TestOverlayImportSQL_SetPeerNamespaceActive(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE wireguard_peers`).
		WithArgs("ns-overlay-peer88", 88).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewOverlayImportSQL(db).SetPeerNamespaceActive(context.Background(), "ns-overlay-peer88", 88); err != nil {
		t.Fatalf("SetPeerNamespaceActive: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
