package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestUnifiedInterfaceGetSQL_GetWireGuardInterfaceRow verifies the WireGuard
// probe binds the id and hands a scannable row back.
func TestUnifiedInterfaceGetSQL_GetWireGuardInterfaceRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM wireguard_interfaces WHERE id = \$1`).
		WithArgs(42).
		WillReturnRows(sqlmock.NewRows([]string{"id", "interface_name"}).AddRow(42, "wg0"))

	var (
		id   int
		name string
	)
	if err := NewUnifiedInterfaceGetSQL(db).GetWireGuardInterfaceRow(context.Background(), 42).Scan(&id, &name); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 42 || name != "wg0" {
		t.Errorf("got id=%d name=%q", id, name)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestUnifiedInterfaceGetSQL_GetOpenVPNInterfaceRow verifies the OpenVPN probe.
func TestUnifiedInterfaceGetSQL_GetOpenVPNInterfaceRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM openvpn_interfaces WHERE id = \$1`).
		WithArgs(43).
		WillReturnRows(sqlmock.NewRows([]string{"id", "interface_name"}).AddRow(43, "tun0"))

	var (
		id   int
		name string
	)
	if err := NewUnifiedInterfaceGetSQL(db).GetOpenVPNInterfaceRow(context.Background(), 43).Scan(&id, &name); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 43 || name != "tun0" {
		t.Errorf("got id=%d name=%q", id, name)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestUnifiedInterfaceGetSQL_GetIPSecInterfaceRow verifies the IPSec probe.
func TestUnifiedInterfaceGetSQL_GetIPSecInterfaceRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM ipsec_interfaces WHERE id = \$1`).
		WithArgs(44).
		WillReturnRows(sqlmock.NewRows([]string{"id", "interface_name"}).AddRow(44, "ipsec0"))

	var (
		id   int
		name string
	)
	if err := NewUnifiedInterfaceGetSQL(db).GetIPSecInterfaceRow(context.Background(), 44).Scan(&id, &name); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 44 || name != "ipsec0" {
		t.Errorf("got id=%d name=%q", id, name)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
