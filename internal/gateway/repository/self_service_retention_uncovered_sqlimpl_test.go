package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// TestSelfServiceSQL_UpdateOwnPassword covers the self password-change UPDATE.
func TestSelfServiceSQL_UpdateOwnPassword(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`UPDATE users SET password_hash = \$1, password_changed_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = \$2`).
		WithArgs("hash", "user-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewSelfServiceSQL(db).UpdateOwnPassword(context.Background(), "hash", "user-1"); err != nil {
		t.Fatalf("UpdateOwnPassword: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestSelfServiceSQL_UpdateOwnPassword_Error(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`UPDATE users SET password_hash`).
		WithArgs("hash", "user-1").
		WillReturnError(errors.New("boom"))

	if err := NewSelfServiceSQL(db).UpdateOwnPassword(context.Background(), "hash", "user-1"); err == nil {
		t.Fatal("expected error, got nil")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestSelfServiceSQL_ListOwnWireGuardDevicesRows covers the WG device list.
func TestSelfServiceSQL_ListOwnWireGuardDevicesRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`(?s)SELECT wp.id, wp.peer_name, wp.public_key, wp.allowed_ips, wp.is_connected,.*FROM wireguard_peers wp\s+JOIN wireguard_interfaces wi ON wp.interface_id = wi.id\s+WHERE wp.user_id = \$1`).
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "peer_name", "public_key", "allowed_ips", "is_connected", "last_handshake", "interface_name", "agent_id"}).
			AddRow(1, "laptop", "PUB", "10.0.0.2/32", true, nil, "wg0", "agentA"))

	rows, err := NewSelfServiceSQL(db).ListOwnWireGuardDevicesRows(context.Background(), "user-1")
	if err != nil {
		t.Fatalf("ListOwnWireGuardDevicesRows: %v", err)
	}
	defer func() { _ = rows.Close() }()

	var count int
	for rows.Next() {
		count++
	}
	if count != 1 {
		t.Errorf("got %d rows, want 1", count)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestSelfServiceSQL_ListOwnIPSecDevicesRows covers the IPSec device list.
func TestSelfServiceSQL_ListOwnIPSecDevicesRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`(?s)SELECT ic.id, ic.connection_name, ic.is_connected, ic.virtual_ip,.*FROM ipsec_connections ic\s+JOIN ipsec_interfaces ii ON ic.interface_id = ii.id\s+WHERE ic.user_id = \$1`).
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "connection_name", "is_connected", "virtual_ip", "interface_name", "agent_id"}).
			AddRow(1, "phone", true, "10.100.126.2", "ipsec0", "agentB"))

	rows, err := NewSelfServiceSQL(db).ListOwnIPSecDevicesRows(context.Background(), "user-1")
	if err != nil {
		t.Fatalf("ListOwnIPSecDevicesRows: %v", err)
	}
	defer func() { _ = rows.Close() }()

	var count int
	for rows.Next() {
		count++
	}
	if count != 1 {
		t.Errorf("got %d rows, want 1", count)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestSelfServiceSQL_GetOwnPeerConfigRow covers the self device-config peer
// lookup with the correlated agent_hostname subquery.
func TestSelfServiceSQL_GetOwnPeerConfigRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`(?s)SELECT wp.peer_name, wp.private_key_encrypted, wp.preshared_key_encrypted,.*FROM wireguard_peers wp\s+JOIN wireguard_interfaces wi ON wp.interface_id = wi.id\s+WHERE wp.id = \$1 AND wp.user_id = \$2`).
		WithArgs(5, "user-1").
		WillReturnRows(sqlmock.NewRows([]string{
			"peer_name", "private_key_encrypted", "preshared_key_encrypted",
			"allowed_ips", "allowed_ips2", "interface_name", "agent_id",
			"dns", "listen_port", "address", "agent_hostname",
		}).AddRow("laptop", "PK", "PSK", "10.0.0.2/32", "10.0.0.2/32", "wg0", "agentA", "1.1.1.1", 51820, "10.0.0.1/24", "host1"))

	var peerName, privKey, psk, allowed1, allowed2, ifName, agentID, dns, address, hostname string
	var listenPort int
	err := NewSelfServiceSQL(db).GetOwnPeerConfigRow(context.Background(), 5, "user-1").
		Scan(&peerName, &privKey, &psk, &allowed1, &allowed2, &ifName, &agentID, &dns, &listenPort, &address, &hostname)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if peerName != "laptop" || hostname != "host1" {
		t.Errorf("unexpected peerName=%q hostname=%q", peerName, hostname)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestRetentionSQL_ListStorageUsageRows covers the per-table storage-usage list.
func TestRetentionSQL_ListStorageUsageRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`(?s)SELECT\s+schemaname,\s+tablename,.*FROM pg_tables\s+WHERE schemaname NOT IN \('pg_catalog', 'information_schema'\)\s+ORDER BY.*LIMIT 50`).
		WillReturnRows(sqlmock.NewRows([]string{"schemaname", "tablename", "total_pretty", "total", "rel_pretty", "rel", "idx_pretty", "idx"}).
			AddRow("public", "users", "1 MB", 1048576, "512 kB", 524288, "512 kB", 524288))

	rows, err := NewRetentionSQL(db).ListStorageUsageRows(context.Background())
	if err != nil {
		t.Fatalf("ListStorageUsageRows: %v", err)
	}
	defer func() { _ = rows.Close() }()

	var count int
	for rows.Next() {
		count++
	}
	if count != 1 {
		t.Errorf("got %d rows, want 1", count)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestRetentionSQL_GetTableCountsRow covers the overview table-counts read.
func TestRetentionSQL_GetTableCountsRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`(?s)SELECT\s+COUNT\(\*\),\s+COUNT\(\*\) FILTER.*FROM pg_tables\s+WHERE schemaname NOT IN \('pg_catalog', 'information_schema'\)`).
		WillReturnRows(sqlmock.NewRows([]string{"total", "timeseries"}).AddRow(120, 14))

	var total, ts int
	if err := NewRetentionSQL(db).GetTableCountsRow(context.Background()).Scan(&total, &ts); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if total != 120 || ts != 14 {
		t.Errorf("got total=%d ts=%d, want 120/14", total, ts)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestRetentionSQL_ListTopTablesBySizeRows covers the LIMIT 10 top-tables list.
func TestRetentionSQL_ListTopTablesBySizeRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`(?s)SELECT\s+schemaname,\s+tablename,.*FROM pg_tables\s+WHERE schemaname NOT IN \('pg_catalog', 'information_schema'\)\s+ORDER BY.*LIMIT 10`).
		WillReturnRows(sqlmock.NewRows([]string{"schemaname", "tablename", "total_pretty", "total", "rel_pretty", "rel", "idx_pretty", "idx"}).
			AddRow("public", "events", "2 MB", 2097152, "1 MB", 1048576, "1 MB", 1048576))

	rows, err := NewRetentionSQL(db).ListTopTablesBySizeRows(context.Background())
	if err != nil {
		t.Fatalf("ListTopTablesBySizeRows: %v", err)
	}
	defer func() { _ = rows.Close() }()

	var count int
	for rows.Next() {
		count++
	}
	if count != 1 {
		t.Errorf("got %d rows, want 1", count)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
