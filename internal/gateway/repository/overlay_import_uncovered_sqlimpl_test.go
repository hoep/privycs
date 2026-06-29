package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// TestOverlayImportSQL_InsertImportedOverlayInterfaceRow verifies the interface
// insert returns the new id.
func TestOverlayImportSQL_InsertImportedOverlayInterfaceRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`INSERT INTO wireguard_interfaces`).
		WithArgs("privycs-system", "wg-imp", 51820, "10.10.0.1/24", "1.1.1.1", 1420, "ENC").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(33))

	var id int
	err := NewOverlayImportSQL(db).
		InsertImportedOverlayInterfaceRow(context.Background(), "privycs-system", "wg-imp", 51820, "10.10.0.1/24", "1.1.1.1", 1420, "ENC").
		Scan(&id)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 33 {
		t.Fatalf("id = %d, want 33", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOverlayImportSQL_FindPeerByEndpointRow verifies the endpoint lookup scans
// id and network_namespace.
func TestOverlayImportSQL_FindPeerByEndpointRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT id, network_namespace FROM wireguard_peers\s+WHERE interface_id = \$1 AND endpoint = \$2`).
		WithArgs(33, "2.2.2.2:51820").
		WillReturnRows(sqlmock.NewRows([]string{"id", "network_namespace"}).AddRow(44, "ns-imp"))

	var (
		id int
		ns string
	)
	err := NewOverlayImportSQL(db).
		FindPeerByEndpointRow(context.Background(), 33, "2.2.2.2:51820").
		Scan(&id, &ns)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
