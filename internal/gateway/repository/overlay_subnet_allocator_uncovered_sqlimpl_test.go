package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// TestOverlaySubnetAllocatorSQL_GetPeerOverlaySubnetRow verifies the
// existing-subnet check scans the cidr text.
func TestOverlaySubnetAllocatorSQL_GetPeerOverlaySubnetRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT overlay_veth_subnet::text\s+FROM wireguard_peers\s+WHERE id = \$1 AND overlay_veth_subnet IS NOT NULL`).
		WithArgs(8).
		WillReturnRows(sqlmock.NewRows([]string{"overlay_veth_subnet"}).AddRow("10.200.0.16/28"))

	var subnet string
	if err := NewOverlaySubnetAllocatorSQL(db).GetPeerOverlaySubnetRow(context.Background(), 8).Scan(&subnet); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if subnet != "10.200.0.16/28" {
		t.Fatalf("subnet = %q", subnet)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
