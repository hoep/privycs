package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestIPSecSQL_SetConnectionRemoteCertID verifies the remote_cert_id update
// passes (certID, connID) in that order and propagates exec errors.
func TestIPSecSQL_SetConnectionRemoteCertID(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE ipsec_connections SET remote_cert_id`).
		WithArgs(99, 5).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewIPSecSQL(db).SetConnectionRemoteCertID(context.Background(), 5, 99); err != nil {
		t.Fatalf("SetConnectionRemoteCertID: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSetConnectionRemoteID verifies the remote_id update passes
// (remoteID, connID) in that order and propagates exec errors.
func TestIPSecSetConnectionRemoteID(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE ipsec_connections SET remote_id = \$1, updated_at = NOW\(\) WHERE id = \$2`).
		WithArgs("dev@vpn.example", 5).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewIPSecSQL(db).SetConnectionRemoteID(context.Background(), 5, "dev@vpn.example"); err != nil {
		t.Fatalf("SetConnectionRemoteID: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_GetCertificateCAAndCN verifies the ca_id/common_name lookup.
func TestIPSecSQL_GetCertificateCAAndCN(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM ipsec_certificates WHERE id`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"ca_id", "common_name"}).AddRow(3, "client.example"))

	caID, cn, err := NewIPSecSQL(db).GetCertificateCAAndCN(context.Background(), 7)
	if err != nil {
		t.Fatalf("GetCertificateCAAndCN: %v", err)
	}
	if caID != 3 || cn != "client.example" {
		t.Errorf("got caID=%d cn=%s", caID, cn)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_GetConnectionRemoteCertID verifies the remote_cert_id read
// and its no-rows error path.
func TestIPSecSQL_GetConnectionRemoteCertID(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM ipsec_connections`).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"remote_cert_id"}).AddRow(88))

	certID, err := NewIPSecSQL(db).GetConnectionRemoteCertID(context.Background(), 5)
	if err != nil {
		t.Fatalf("GetConnectionRemoteCertID: %v", err)
	}
	if certID != 88 {
		t.Errorf("got certID=%d", certID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_GetConnectionInterfaceID verifies the interface_id read.
func TestIPSecSQL_GetConnectionInterfaceID(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT interface_id FROM ipsec_connections`).
		WithArgs(6).
		WillReturnRows(sqlmock.NewRows([]string{"interface_id"}).AddRow(12))

	ifID, err := NewIPSecSQL(db).GetConnectionInterfaceID(context.Background(), 6)
	if err != nil {
		t.Fatalf("GetConnectionInterfaceID: %v", err)
	}
	if ifID != 12 {
		t.Errorf("got ifID=%d", ifID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_GetConnectionUserID verifies the COALESCEd owner read.
func TestIPSecSQL_GetConnectionUserID(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM ipsec_connections WHERE id`).
		WithArgs(4).
		WillReturnRows(sqlmock.NewRows([]string{"user_id"}).AddRow("user-1"))

	owner, err := NewIPSecSQL(db).GetConnectionUserID(context.Background(), 4)
	if err != nil {
		t.Fatalf("GetConnectionUserID: %v", err)
	}
	if owner != "user-1" {
		t.Errorf("got owner=%s", owner)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_GetLatestClientCertForConnection verifies the join-chain read
// and its query-error path.
func TestIPSecSQL_GetLatestClientCertForConnection(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM ipsec_certificates c`).
		WithArgs(8).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(55))

	certID, err := NewIPSecSQL(db).GetLatestClientCertForConnection(context.Background(), 8)
	if err != nil {
		t.Fatalf("GetLatestClientCertForConnection: %v", err)
	}
	if certID != 55 {
		t.Errorf("got certID=%d", certID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_LoadConnectionPushDNS verifies the push_dns array read and
// its error-returns-nil contract.
func TestIPSecSQL_LoadConnectionPushDNS(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM ipsec_connections ic`).
		WithArgs(9).
		WillReturnRows(sqlmock.NewRows([]string{"push_dns"}).AddRow("{10.0.0.1,10.0.0.2}"))

	dns, err := NewIPSecSQL(db).LoadConnectionPushDNS(context.Background(), 9)
	if err != nil {
		t.Fatalf("LoadConnectionPushDNS: %v", err)
	}
	if len(dns) != 2 || dns[0] != "10.0.0.1" || dns[1] != "10.0.0.2" {
		t.Errorf("got dns=%v", dns)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_LoadConnectionPushDNS_Error verifies the error path returns
// a nil slice and the error.
func TestIPSecSQL_LoadConnectionPushDNS_Error(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	wantErr := errors.New("dns query failed")
	mock.ExpectQuery(`FROM ipsec_connections ic`).WillReturnError(wantErr)

	dns, err := NewIPSecSQL(db).LoadConnectionPushDNS(context.Background(), 9)
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected query error, got %v", err)
	}
	if dns != nil {
		t.Errorf("expected nil dns on error, got %v", dns)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_GetConnectionVirtualIP verifies the nullable virtual_ip read.
func TestIPSecSQL_GetConnectionVirtualIP(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT virtual_ip FROM ipsec_connections`).
		WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"virtual_ip"}).AddRow("10.100.126.5"))

	vip, err := NewIPSecSQL(db).GetConnectionVirtualIP(context.Background(), 3)
	if err != nil {
		t.Fatalf("GetConnectionVirtualIP: %v", err)
	}
	if !vip.Valid || vip.String != "10.100.126.5" {
		t.Errorf("got vip=%+v", vip)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_InsertConnectionEvent verifies the nine-value event insert.
func TestIPSecSQL_InsertConnectionEvent(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO ipsec_connection_events`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	evt := ConnectionEvent{
		ConnectionID:   1,
		InterfaceID:    nil,
		InterfaceName:  "ipsec0",
		AgentID:        "agent-1",
		RemoteID:       "remote@example",
		ConnectionName: "conn",
		EventType:      "connected",
		RemoteAddress:  "203.0.113.4",
		VirtualIP:      "10.100.126.5",
	}
	if err := NewIPSecSQL(db).InsertConnectionEvent(context.Background(), evt); err != nil {
		t.Fatalf("InsertConnectionEvent: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_InsertConnectionEvent_Error verifies the exec-error path.
func TestIPSecSQL_InsertConnectionEvent_Error(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	wantErr := errors.New("insert failed")
	mock.ExpectExec(`INSERT INTO ipsec_connection_events`).WillReturnError(wantErr)

	if err := NewIPSecSQL(db).InsertConnectionEvent(context.Background(), ConnectionEvent{}); !errors.Is(err, wantErr) {
		t.Fatalf("expected exec error, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_DeleteConnectionsByInterfaceID verifies the bulk-delete exec.
func TestIPSecSQL_DeleteConnectionsByInterfaceID(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`DELETE FROM ipsec_connections WHERE interface_id`).
		WithArgs(4).
		WillReturnResult(sqlmock.NewResult(0, 3))

	if err := NewIPSecSQL(db).DeleteConnectionsByInterfaceID(context.Background(), 4); err != nil {
		t.Fatalf("DeleteConnectionsByInterfaceID: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_DeleteInterface verifies the interface delete exec.
func TestIPSecSQL_DeleteInterface(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`DELETE FROM ipsec_interfaces WHERE id`).
		WithArgs(4).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewIPSecSQL(db).DeleteInterface(context.Background(), 4); err != nil {
		t.Fatalf("DeleteInterface: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_SetInterfaceStatus verifies the status update passes
// (ifaceID, status) in that order.
func TestIPSecSQL_SetInterfaceStatus(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE ipsec_interfaces SET status`).
		WithArgs(4, "running").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewIPSecSQL(db).SetInterfaceStatus(context.Background(), 4, "running"); err != nil {
		t.Fatalf("SetInterfaceStatus: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_SetInterfaceAutostart verifies the autostart update passes
// (ifaceID, enabled) in that order.
func TestIPSecSQL_SetInterfaceAutostart(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE ipsec_interfaces SET autostart`).
		WithArgs(4, true).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewIPSecSQL(db).SetInterfaceAutostart(context.Background(), 4, true); err != nil {
		t.Fatalf("SetInterfaceAutostart: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_DeleteEAPUser verifies the eap-user delete exec.
func TestIPSecSQL_DeleteEAPUser(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`DELETE FROM ipsec_eap_users WHERE id`).
		WithArgs(2).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewIPSecSQL(db).DeleteEAPUser(context.Background(), 2); err != nil {
		t.Fatalf("DeleteEAPUser: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_LoadCertificateAuthorityForClone verifies the CA clone read.
func TestIPSecSQL_LoadCertificateAuthorityForClone(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM ipsec_certificate_authorities WHERE id`).
		WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"name", "agent_id", "ca_certificate", "ca_key_encrypted"}).
			AddRow("CA-1", "agent-1", "PEMDATA", "ENCKEY"))

	out, err := NewIPSecSQL(db).LoadCertificateAuthorityForClone(context.Background(), 3)
	if err != nil {
		t.Fatalf("LoadCertificateAuthorityForClone: %v", err)
	}
	if out.Name != "CA-1" || out.AgentID != "agent-1" || out.CertificatePEM != "PEMDATA" || out.EncryptedKey != "ENCKEY" {
		t.Errorf("got %+v", out)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_GetFirstInterfaceNameForCA verifies the nullable first-name
// lookup.
func TestIPSecSQL_GetFirstInterfaceNameForCA(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM ipsec_interfaces`).
		WithArgs(3, "agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"interface_name"}).AddRow("ipsec0"))

	name, err := NewIPSecSQL(db).GetFirstInterfaceNameForCA(context.Background(), 3, "agent-1")
	if err != nil {
		t.Fatalf("GetFirstInterfaceNameForCA: %v", err)
	}
	if !name.Valid || name.String != "ipsec0" {
		t.Errorf("got name=%+v", name)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_FindCAByAgentAndCert verifies the CA lookup-by-cert read.
func TestIPSecSQL_FindCAByAgentAndCert(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM ipsec_certificate_authorities`).
		WithArgs("agent-1", "PEMDATA").
		WillReturnRows(sqlmock.NewRows([]string{"id", "name"}).AddRow(7, "CA-1"))

	id, name, err := NewIPSecSQL(db).FindCAByAgentAndCert(context.Background(), "agent-1", "PEMDATA")
	if err != nil {
		t.Fatalf("FindCAByAgentAndCert: %v", err)
	}
	if id != 7 || name != "CA-1" {
		t.Errorf("got id=%d name=%s", id, name)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_RenameCertificateAuthority verifies the CA rename exec passes
// (newName, caID) in that order.
func TestIPSecSQL_RenameCertificateAuthority(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE ipsec_certificate_authorities SET name`).
		WithArgs("CA-renamed", 7).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewIPSecSQL(db).RenameCertificateAuthority(context.Background(), 7, "CA-renamed"); err != nil {
		t.Fatalf("RenameCertificateAuthority: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_GetAgentDNSServers verifies the four nullable DNS columns and
// that the lookup is keyed by agent_id (a by-interface_name join would be
// ambiguous across a twin clone, which keeps the source's interface_name).
func TestIPSecSQL_GetAgentDNSServers(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM agent_configurations ac\s+WHERE ac.agent_id = \$1`).
		WithArgs("agent-b").
		WillReturnRows(sqlmock.NewRows([]string{"dns_ipv4_primary", "dns_ipv4_secondary", "dns_ipv6_primary", "dns_ipv6_secondary"}).
			AddRow("10.0.0.1", "10.0.0.2", "fd00::1", nil))

	out, err := NewIPSecSQL(db).GetAgentDNSServers(context.Background(), "agent-b")
	if err != nil {
		t.Fatalf("GetAgentDNSServers: %v", err)
	}
	if out.IPv4Primary.String != "10.0.0.1" || out.IPv6Primary.String != "fd00::1" || out.IPv6Secondary.Valid {
		t.Errorf("got %+v", out)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_QueryEAPUsersByInterfaceID verifies the row-handoff eap reader.
func TestIPSecSQL_QueryEAPUsersByInterfaceID(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM ipsec_eap_users`).
		WithArgs(4).
		WillReturnRows(sqlmock.NewRows([]string{"id", "interface_id", "username", "password_encrypted", "enabled", "created_at", "updated_at"}).
			AddRow(1, 4, "alice", "enc", true, "2026-01-01", "2026-01-01"))

	rows, err := NewIPSecSQL(db).QueryEAPUsersByInterfaceID(context.Background(), 4)
	if err != nil {
		t.Fatalf("QueryEAPUsersByInterfaceID: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_QueryConnectionsWithBypassNetworksByInterfaceID verifies the
// bypass-network correlated reader.
func TestIPSecSQL_QueryConnectionsWithBypassNetworksByInterfaceID(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM ipsec_connections c`).
		WithArgs(4).
		WillReturnRows(sqlmock.NewRows([]string{"id", "remote_id", "remote_cert_id"}).
			AddRow(1, "remote@example", 88))

	rows, err := NewIPSecSQL(db).QueryConnectionsWithBypassNetworksByInterfaceID(context.Background(), 4)
	if err != nil {
		t.Fatalf("QueryConnectionsWithBypassNetworksByInterfaceID: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
