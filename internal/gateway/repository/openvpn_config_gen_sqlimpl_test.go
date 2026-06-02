package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestOpenVPNConfigGenSQL_GetAgentPublicAddressRow verifies the
// server-address resolution read.
func TestOpenVPNConfigGenSQL_GetAgentPublicAddressRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT public_ipv4, public_ipv6, public_fqdn, endpoint_preference`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"v4", "v6", "fqdn", "pref"}).
			AddRow("1.2.3.4", nil, "host.example", "auto"))

	var v4, fqdn, pref string
	var v6 interface{}
	if err := NewOpenVPNConfigGenSQL(db).GetAgentPublicAddressRow(context.Background(), "agent-1").Scan(&v4, &v6, &fqdn, &pref); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if fqdn != "host.example" {
		t.Errorf("got %q", fqdn)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNConfigGenSQL_SetOpenVPNClientConfigFile verifies the config_file
// write.
func TestOpenVPNConfigGenSQL_SetOpenVPNClientConfigFile(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE openvpn_clients SET config_file = \$1, updated_at = NOW\(\) WHERE id = \$2`).
		WithArgs("client\nproto udp\n", 7).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewOpenVPNConfigGenSQL(db).SetOpenVPNClientConfigFile(context.Background(), "client\nproto udp\n", 7); err != nil {
		t.Fatalf("SetOpenVPNClientConfigFile: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNConfigGenSQL_ListOpenVPNClientIDsForRegenRows verifies the
// non-revoked client enumeration.
func TestOpenVPNConfigGenSQL_ListOpenVPNClientIDsForRegenRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT id FROM openvpn_clients WHERE interface_id = \$1 AND certificate_revoked = false`).
		WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(7))

	rows, err := NewOpenVPNConfigGenSQL(db).ListOpenVPNClientIDsForRegenRows(context.Background(), 3)
	if err != nil {
		t.Fatalf("ListOpenVPNClientIDsForRegenRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
