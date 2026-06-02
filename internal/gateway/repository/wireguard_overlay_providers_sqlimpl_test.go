package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestWireGuardSQL_ListOverlayProvidersRows verifies the overlay-provider list
// binds countryCode twice and healthyOnly, and filters overlay_providers.
func TestWireGuardSQL_ListOverlayProvidersRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM wireguard_peers p\s+JOIN wireguard_interfaces i.*WHERE i.interface_role = 'overlay_providers'.*ORDER BY p.created_at DESC`).
		WithArgs("AT", "AT", true).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	rows, err := NewWireGuardSQL(db).ListOverlayProvidersRows(context.Background(), "AT", true)
	if err != nil {
		t.Fatalf("ListOverlayProvidersRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
