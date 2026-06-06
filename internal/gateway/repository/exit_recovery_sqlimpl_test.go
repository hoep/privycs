package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestExitRecoverySQL_GetOpenVPNExitConfigRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM openvpn_overlay_exits\s+WHERE exit_name = \$1`).
		WithArgs("exitA").
		WillReturnRows(sqlmock.NewRows([]string{"extra_config", "server_hostname", "port", "protocol"}).
			AddRow("", "vpn.example", 1194, "udp"))

	var cfg, host, proto string
	var port int
	if err := NewExitRecoverySQL(db).GetOpenVPNExitConfigRow(context.Background(), "exitA").Scan(&cfg, &host, &port, &proto); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if host != "vpn.example" || port != 1194 {
		t.Errorf("unexpected: host=%q port=%d", host, port)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitRecoverySQL_ListOfflineWireGuardExitsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM wireguard_peers wp.+interface_role = 'overlay_providers'.+health_status IN \('offline', 'unhealthy'\)`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	rows, err := NewExitRecoverySQL(db).ListOfflineWireGuardExitsRows(context.Background())
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitRecoverySQL_ListOfflineOpenVPNExitsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM openvpn_overlay_exits\s+WHERE network_namespace IS NOT NULL.+health_status IN \('offline', 'unhealthy'\)`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	rows, err := NewExitRecoverySQL(db).ListOfflineOpenVPNExitsRows(context.Background())
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
