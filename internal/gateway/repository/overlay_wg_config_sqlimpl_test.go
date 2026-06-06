package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestOverlayWGConfigSQL_GetOverlayPeerConfigRow verifies the config-gen
// projection filters on overlay_providers and binds the peer id.
func TestOverlayWGConfigSQL_GetOverlayPeerConfigRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`WHERE p.id = \$1\s+AND i.interface_role = 'overlay_providers'`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"id", "interface_id"}).AddRow(7, 3))

	rows := NewOverlayWGConfigSQL(db).GetOverlayPeerConfigRow(context.Background(), 7)
	var id, ifaceID int
	if err := rows.Scan(&id, &ifaceID); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 7 {
		t.Errorf("got %d, want 7", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOverlayWGConfigSQL_GetPeerValidationFieldsRow verifies the validation
// read.
func TestOverlayWGConfigSQL_GetPeerValidationFieldsRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM wireguard_peers p\s+JOIN wireguard_interfaces i.*WHERE p.id = \$1`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"private_key_encrypted", "address", "public_key", "endpoint"}).
			AddRow("ENC", "10.0.0.1/24", "PUB", "host:51820"))

	var pk, addr, pub, ep string
	err = NewOverlayWGConfigSQL(db).GetPeerValidationFieldsRow(context.Background(), 7).Scan(&pk, &addr, &pub, &ep)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if pub != "PUB" {
		t.Errorf("got %q", pub)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOverlayWGConfigSQL_ListOverlayProviderPeerIDsRows verifies the peer
// enumeration requires a namespace.
func TestOverlayWGConfigSQL_ListOverlayProviderPeerIDsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`WHERE i.interface_role = 'overlay_providers'\s+AND p.network_namespace IS NOT NULL`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(7))

	rows, err := NewOverlayWGConfigSQL(db).ListOverlayProviderPeerIDsRows(context.Background())
	if err != nil {
		t.Fatalf("ListOverlayProviderPeerIDsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
