package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestOpenVPNSQL_GetInterfaceServerNetworkIPv6 verifies the COALESCEd IPv6
// read binds the interface id.
func TestOpenVPNSQL_GetInterfaceServerNetworkIPv6(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT COALESCE\(server_network_ipv6, ''\)\s+FROM openvpn_interfaces WHERE id = \$1`).
		WithArgs(8).
		WillReturnRows(sqlmock.NewRows([]string{"coalesce"}).AddRow("fd00::/64"))

	got, err := NewOpenVPNSQL(db).GetInterfaceServerNetworkIPv6(context.Background(), 8)
	if err != nil {
		t.Fatalf("GetInterfaceServerNetworkIPv6: %v", err)
	}
	if got != "fd00::/64" {
		t.Errorf("got %q, want fd00::/64", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
