package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestHealthCheckSQL_UpdateWireGuardExitHealth verifies the WG health
// write binds (status, isConnected, id) and does not touch is_active.
func TestHealthCheckSQL_UpdateWireGuardExitHealth(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE wireguard_peers\s+SET health_status = \$1,\s+is_connected = \$2`).
		WithArgs("healthy", true, 7).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewHealthCheckSQL(db).UpdateWireGuardExitHealth(context.Background(), "healthy", true, 7); err != nil {
		t.Fatalf("UpdateWireGuardExitHealth: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestHealthCheckSQL_UpdateOpenVPNExitHealth verifies the OVPN health
// write binds (status, id) only.
func TestHealthCheckSQL_UpdateOpenVPNExitHealth(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE openvpn_overlay_exits\s+SET health_status = \$1`).
		WithArgs("offline", 3).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewHealthCheckSQL(db).UpdateOpenVPNExitHealth(context.Background(), "offline", 3); err != nil {
		t.Fatalf("UpdateOpenVPNExitHealth: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestHealthCheckSQL_GetIPSecHealthStatsRow verifies the stats roll-up
// returns the (healthy, offline) counts.
func TestHealthCheckSQL_GetIPSecHealthStatsRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM ipsec_overlay_exits\s+WHERE network_namespace IS NOT NULL`).
		WillReturnRows(sqlmock.NewRows([]string{"healthy", "offline"}).AddRow(4, 1))

	var healthy, offline int
	if err := NewHealthCheckSQL(db).GetIPSecHealthStatsRow(context.Background()).Scan(&healthy, &offline); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if healthy != 4 || offline != 1 {
		t.Errorf("got (%d,%d), want (4,1)", healthy, offline)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestHealthCheckSQL_ListWireGuardExitsRows verifies the overlay-provider
// exit list issues the bound query and hands rows back.
func TestHealthCheckSQL_ListWireGuardExitsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`WHERE wi.interface_role = 'overlay_providers'`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	rows, err := NewHealthCheckSQL(db).ListWireGuardExitsRows(context.Background())
	if err != nil {
		t.Fatalf("ListWireGuardExitsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one exit row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
