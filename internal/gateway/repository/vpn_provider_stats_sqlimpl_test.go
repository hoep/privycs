package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestVPNProviderStatsSQL_GetVPNProviderPeerStatsRow verifies the CTE roll-up
// returns connected/healthy counts.
func TestVPNProviderStatsSQL_GetVPNProviderPeerStatsRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)WITH overlay_provider_interfaces AS.*FROM wireguard_peers\s+WHERE interface_id IN`).
		WillReturnRows(sqlmock.NewRows([]string{"connected_peers", "healthy_peers"}).AddRow(4, 3))

	var connected, healthy int
	err = NewVPNProviderStatsSQL(db).GetVPNProviderPeerStatsRow(context.Background()).Scan(&connected, &healthy)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if connected != 4 || healthy != 3 {
		t.Errorf("got connected=%d healthy=%d, want 4/3", connected, healthy)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
