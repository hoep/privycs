package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestNginxAccessControlSQL_CountACMRulesForNetworkRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)SELECT COUNT\(\*\) FROM \(.+access_control_matrix.+UNION ALL.+network_group_members`).
		WithArgs("net-1").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))

	var n int
	if err := NewNginxAccessControlSQL(db).CountACMRulesForNetworkRow(context.Background(), "net-1").Scan(&n); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if n != 3 {
		t.Errorf("n = %d", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestNginxAccessControlSQL_ResolveServiceAccessIPsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)WITH permitted_users AS.+denied_users AS.+effective_users AS.+FROM wireguard_peers wp.+FROM ipsec_connections ic.+FROM openvpn_clients oc.+FROM vpn_peers vp.+ORDER BY ip`).
		WithArgs("net-1").
		WillReturnRows(sqlmock.NewRows([]string{"ip"}).AddRow("10.100.0.2"))

	rows, err := NewNginxAccessControlSQL(db).ResolveServiceAccessIPsRows(context.Background(), "net-1")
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

func TestNginxAccessControlSQL_ListActiveServicesWithDNSRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)SELECT id, network_id::text, open_without_rules\s+FROM services\s+WHERE is_active = true AND dns_name IS NOT NULL`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "network_id", "open_without_rules"}).AddRow(1, "net-1", false))

	rows, err := NewNginxAccessControlSQL(db).ListActiveServicesWithDNSRows(context.Background())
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
