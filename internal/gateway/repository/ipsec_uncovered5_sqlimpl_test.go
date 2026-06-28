package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// errIPSec5 is a sentinel for query/exec-error paths in this file.
var errIPSec5 = errors.New("ipsec5 boom")

// --- simple DELETE / UPDATE exec methods -----------------------------------

func TestIPSecSQL_DeleteCertificatesByCAID(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`DELETE FROM ipsec_certificates WHERE ca_id`).
		WithArgs(3).WillReturnResult(sqlmock.NewResult(0, 2))
	if err := NewIPSecSQL(db).DeleteCertificatesByCAID(context.Background(), 3); err != nil {
		t.Fatalf("DeleteCertificatesByCAID: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_DeleteCertificateAuthority_Error(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`DELETE FROM ipsec_certificate_authorities WHERE id`).
		WithArgs(3).WillReturnError(errIPSec5)
	if err := NewIPSecSQL(db).DeleteCertificateAuthority(context.Background(), 3); !errors.Is(err, errIPSec5) {
		t.Fatalf("expected error, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_RevokeCertificate(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE ipsec_certificates SET revoked = true`).
		WithArgs(7, "compromise").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewIPSecSQL(db).RevokeCertificate(context.Background(), 7, "compromise"); err != nil {
		t.Fatalf("RevokeCertificate: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_SetCertificateEncryptedPrivateKey(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE ipsec_certificates SET private_key_encrypted`).
		WithArgs("enc", 9).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewIPSecSQL(db).SetCertificateEncryptedPrivateKey(context.Background(), 9, "enc"); err != nil {
		t.Fatalf("SetCertificateEncryptedPrivateKey: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_AssignInterfacePKIRefs(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE ipsec_interfaces`).
		WithArgs(3, 5, "id@x", 4).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewIPSecSQL(db).AssignInterfacePKIRefs(context.Background(), 4, 3, 5, "id@x"); err != nil {
		t.Fatalf("AssignInterfacePKIRefs: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_SetEAPUserEncryptedPassword(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE ipsec_eap_users SET password_encrypted`).
		WithArgs("enc", 2).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewIPSecSQL(db).SetEAPUserEncryptedPassword(context.Background(), 2, "enc"); err != nil {
		t.Fatalf("SetEAPUserEncryptedPassword: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_DeleteConnectionBypassNetworks(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`DELETE FROM ipsec_bypass_networks WHERE connection_id`).
		WithArgs(5).WillReturnResult(sqlmock.NewResult(0, 3))
	if err := NewIPSecSQL(db).DeleteConnectionBypassNetworks(context.Background(), 5); err != nil {
		t.Fatalf("DeleteConnectionBypassNetworks: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_DeleteConnectionRoutingRules(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`DELETE FROM peer_routing_rules WHERE ipsec_connection_id`).
		WithArgs(5).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewIPSecSQL(db).DeleteConnectionRoutingRules(context.Background(), 5); err != nil {
		t.Fatalf("DeleteConnectionRoutingRules: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_DeleteOverlayExitsByProvider(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`DELETE FROM ipsec_overlay_exits WHERE provider_id`).
		WithArgs(2).WillReturnResult(sqlmock.NewResult(0, 4))
	if err := NewIPSecSQL(db).DeleteOverlayExitsByProvider(context.Background(), 2); err != nil {
		t.Fatalf("DeleteOverlayExitsByProvider: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_DeleteOverlayProvider(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`DELETE FROM ipsec_overlay_providers WHERE id`).
		WithArgs(2).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewIPSecSQL(db).DeleteOverlayProvider(context.Background(), 2); err != nil {
		t.Fatalf("DeleteOverlayProvider: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_DeleteOverlayExit(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`DELETE FROM ipsec_overlay_exits WHERE id`).
		WithArgs(6).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewIPSecSQL(db).DeleteOverlayExit(context.Background(), 6); err != nil {
		t.Fatalf("DeleteOverlayExit: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_InsertConnectionBypassNetwork(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`INSERT INTO ipsec_bypass_networks`).
		WithArgs(5, "10.0.0.0/8", "bypass").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewIPSecSQL(db).InsertConnectionBypassNetwork(context.Background(), 5, "10.0.0.0/8", "bypass"); err != nil {
		t.Fatalf("InsertConnectionBypassNetwork: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_DeleteConnectionBypassNetwork(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`DELETE FROM ipsec_bypass_networks WHERE connection_id`).
		WithArgs(5, "10.0.0.0/8", "bypass").WillReturnResult(sqlmock.NewResult(0, 1))
	res, err := NewIPSecSQL(db).DeleteConnectionBypassNetwork(context.Background(), 5, "10.0.0.0/8", "bypass")
	if err != nil {
		t.Fatalf("DeleteConnectionBypassNetwork: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		t.Errorf("got rows=%d", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- COUNT / scalar getters ------------------------------------------------

func TestIPSecSQL_CountConnectionsByNameOnInterface(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM ipsec_connections WHERE interface_id`).
		WithArgs(4, "conn-1").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))
	n, err := NewIPSecSQL(db).CountConnectionsByNameOnInterface(context.Background(), 4, "conn-1")
	if err != nil || n != 2 {
		t.Fatalf("got n=%d err=%v", n, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_CountOverlayConnectionsByID(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_connections c`).
		WithArgs(5).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	n, err := NewIPSecSQL(db).CountOverlayConnectionsByID(context.Background(), 5)
	if err != nil || n != 1 {
		t.Fatalf("got n=%d err=%v", n, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_CountOverlayConnectionsByID_Error(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_connections c`).
		WithArgs(5).WillReturnError(errIPSec5)
	if _, err := NewIPSecSQL(db).CountOverlayConnectionsByID(context.Background(), 5); !errors.Is(err, errIPSec5) {
		t.Fatalf("expected error, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_GetConnectionLastSeenAndCountry(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_connections`).
		WithArgs(5).WillReturnRows(sqlmock.NewRows([]string{"ip", "country"}).AddRow("1.2.3.4", ""))
	ip, country, err := NewIPSecSQL(db).GetConnectionLastSeenAndCountry(context.Background(), 5)
	if err != nil {
		t.Fatalf("GetConnectionLastSeenAndCountry: %v", err)
	}
	if ip.String != "1.2.3.4" || country.String != "" {
		t.Errorf("got ip=%v country=%v", ip, country)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_ConnectionExists_True(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM ipsec_connections WHERE id`).
		WithArgs(5).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	exists, err := NewIPSecSQL(db).ConnectionExists(context.Background(), 5)
	if err != nil || !exists {
		t.Fatalf("got exists=%v err=%v", exists, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_GetConnectionProviderInterfaceID(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_connections ic`).
		WithArgs(5).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(8))
	id, err := NewIPSecSQL(db).GetConnectionProviderInterfaceID(context.Background(), 5)
	if err != nil || id != 8 {
		t.Fatalf("got id=%d err=%v", id, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_IncrementAndReturnCASerial(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`UPDATE ipsec_certificate_authorities`).
		WithArgs(3).WillReturnRows(sqlmock.NewRows([]string{"ca_serial"}).AddRow(int64(42)))
	serial, err := NewIPSecSQL(db).IncrementAndReturnCASerial(context.Background(), 3)
	if err != nil || serial != 42 {
		t.Fatalf("got serial=%d err=%v", serial, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- ListRevokedSerials + ListConnectionRemoteCertRefs row scanners --------

func TestIPSecSQL_ListRevokedSerials(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT serial_number FROM ipsec_certificates WHERE ca_id`).
		WithArgs(3).WillReturnRows(sqlmock.NewRows([]string{"serial"}).AddRow("AA").AddRow("BB"))
	serials, err := NewIPSecSQL(db).ListRevokedSerials(context.Background(), 3)
	if err != nil {
		t.Fatalf("ListRevokedSerials: %v", err)
	}
	if len(serials) != 2 || serials[0] != "AA" {
		t.Errorf("got %v", serials)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_ListRevokedSerials_QueryError(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT serial_number FROM ipsec_certificates WHERE ca_id`).
		WithArgs(3).WillReturnError(errIPSec5)
	if _, err := NewIPSecSQL(db).ListRevokedSerials(context.Background(), 3); !errors.Is(err, errIPSec5) {
		t.Fatalf("expected error, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_ListConnectionRemoteCertRefs(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_connections`).
		WithArgs(4).WillReturnRows(sqlmock.NewRows([]string{"id", "remote_cert_id"}).AddRow(1, 10).AddRow(2, 20))
	refs, err := NewIPSecSQL(db).ListConnectionRemoteCertRefs(context.Background(), 4)
	if err != nil {
		t.Fatalf("ListConnectionRemoteCertRefs: %v", err)
	}
	if len(refs) != 2 || refs[0].ConnID != 1 || refs[1].RemoteCertID != 20 {
		t.Errorf("got %+v", refs)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_ListConnectionRemoteCertRefs_QueryError(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_connections`).
		WithArgs(4).WillReturnError(errIPSec5)
	if _, err := NewIPSecSQL(db).ListConnectionRemoteCertRefs(context.Background(), 4); !errors.Is(err, errIPSec5) {
		t.Fatalf("expected error, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- BypassNetworksByConnectionAndTypeRows ---------------------------------

func TestIPSecSQL_BypassNetworksByConnectionAndTypeRows(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_bypass_networks`).
		WithArgs(5, "bypass").
		WillReturnRows(sqlmock.NewRows([]string{"network", "enabled", "network_type"}).AddRow("10.0.0.0/8", true, "bypass"))
	rows, err := NewIPSecSQL(db).BypassNetworksByConnectionAndTypeRows(context.Background(), 5, "bypass")
	if err != nil {
		t.Fatalf("BypassNetworksByConnectionAndTypeRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- *sql.Row connection-lookup chain (connect / disconnect) ---------------

func TestIPSecSQL_GetConnectionConnectionStateRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_connections ic`).
		WithArgs(5).WillReturnRows(sqlmock.NewRows([]string{"vip", "vip6", "agent", "name", "connected"}).
		AddRow("10.0.0.1", nil, "agent-1", "ipsec0", true))
	var vip, vip6, agent, name interface{}
	var connected bool
	err := NewIPSecSQL(db).GetConnectionConnectionStateRow(context.Background(), 5).Scan(&vip, &vip6, &agent, &name, &connected)
	if err != nil || !connected {
		t.Fatalf("scan: connected=%v err=%v", connected, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_GetConnectionRoutingDetailsRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_connections ic`).
		WithArgs(5).WillReturnRows(sqlmock.NewRows([]string{"agent", "name", "vip", "vip6"}).
		AddRow("agent-1", "ipsec0", "10.0.0.1", nil))
	var agent, name, vip string
	var vip6 interface{}
	if err := NewIPSecSQL(db).GetConnectionRoutingDetailsRow(context.Background(), 5).Scan(&agent, &name, &vip, &vip6); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_FindConnectionByRemoteIDRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`ic.remote_id = \$3`).
		WithArgs("ipsec0", "agent-1", "rid").
		WillReturnRows(sqlmock.NewRows([]string{"id", "iface", "role"}).AddRow(5, 4, "server"))
	var id, iface int
	var role string
	if err := NewIPSecSQL(db).FindConnectionByRemoteIDRow(context.Background(), "ipsec0", "agent-1", "rid").Scan(&id, &iface, &role); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 5 || role != "server" {
		t.Errorf("got id=%d role=%s", id, role)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_FindConnectionByConnectionNameRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`LOWER\(ic.connection_name\) = LOWER\(\$3\)`).
		WithArgs("ipsec0", "agent-1", "Conn").
		WillReturnRows(sqlmock.NewRows([]string{"id", "iface", "role"}).AddRow(5, 4, "server"))
	var id, iface int
	var role string
	if err := NewIPSecSQL(db).FindConnectionByConnectionNameRow(context.Background(), "ipsec0", "agent-1", "Conn").Scan(&id, &iface, &role); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_FindConnectionByCertCNRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`JOIN ipsec_certificates cert`).
		WithArgs("ipsec0", "agent-1", "cn").
		WillReturnRows(sqlmock.NewRows([]string{"id", "iface", "role"}).AddRow(5, 4, "server"))
	var id, iface int
	var role string
	if err := NewIPSecSQL(db).FindConnectionByCertCNRow(context.Background(), "ipsec0", "agent-1", "cn").Scan(&id, &iface, &role); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_FindAnyConnectionOnInterfaceRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_connections ic`).
		WithArgs("ipsec0", "agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "iface", "role"}).AddRow(5, 4, "server"))
	var id, iface int
	var role string
	if err := NewIPSecSQL(db).FindAnyConnectionOnInterfaceRow(context.Background(), "ipsec0", "agent-1").Scan(&id, &iface, &role); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_FindConnectionForDisconnectByRemoteIDRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`ic.remote_id = \$3`).
		WithArgs("ipsec0", "agent-1", "rid").
		WillReturnRows(sqlmock.NewRows([]string{"id", "vip"}).AddRow(5, "10.0.0.1"))
	var id int
	var vip string
	if err := NewIPSecSQL(db).FindConnectionForDisconnectByRemoteIDRow(context.Background(), "ipsec0", "agent-1", "rid").Scan(&id, &vip); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_FindConnectionForDisconnectByConnectionNameRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`LOWER\(ic.connection_name\) = LOWER\(\$3\)`).
		WithArgs("ipsec0", "agent-1", "Conn").
		WillReturnRows(sqlmock.NewRows([]string{"id", "vip"}).AddRow(5, "10.0.0.1"))
	var id int
	var vip string
	if err := NewIPSecSQL(db).FindConnectionForDisconnectByConnectionNameRow(context.Background(), "ipsec0", "agent-1", "Conn").Scan(&id, &vip); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_FindConnectionForDisconnectByCertCNRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`JOIN ipsec_certificates cert`).
		WithArgs("ipsec0", "agent-1", "cn").
		WillReturnRows(sqlmock.NewRows([]string{"id", "vip"}).AddRow(5, "10.0.0.1"))
	var id int
	var vip string
	if err := NewIPSecSQL(db).FindConnectionForDisconnectByCertCNRow(context.Background(), "ipsec0", "agent-1", "cn").Scan(&id, &vip); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_FindAnyConnectionForDisconnectOnInterfaceRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_connections ic`).
		WithArgs("ipsec0", "agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "vip"}).AddRow(5, "10.0.0.1"))
	var id int
	var vip string
	if err := NewIPSecSQL(db).FindAnyConnectionForDisconnectOnInterfaceRow(context.Background(), "ipsec0", "agent-1").Scan(&id, &vip); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- connect / disconnect status writers -----------------------------------

func TestIPSecSQL_ClearStaleVIPs(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE ipsec_connections`).
		WithArgs("10.0.0.1", "fd00::1", 5).WillReturnResult(sqlmock.NewResult(0, 1))
	res, err := NewIPSecSQL(db).ClearStaleVIPs(context.Background(), "10.0.0.1", "fd00::1", 5)
	if err != nil {
		t.Fatalf("ClearStaleVIPs: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		t.Errorf("got rows=%d", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_SetConnectionConnected(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE ipsec_connections`).
		WithArgs("10.0.0.1", nil, "1.2.3.4", 5).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewIPSecSQL(db).SetConnectionConnected(context.Background(), 5, "10.0.0.1", nil, "1.2.3.4"); err != nil {
		t.Fatalf("SetConnectionConnected: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_SetConnectionConnectedNoAddr(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE ipsec_connections`).
		WithArgs("10.0.0.1", nil, 5).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewIPSecSQL(db).SetConnectionConnectedNoAddr(context.Background(), 5, "10.0.0.1", nil); err != nil {
		t.Fatalf("SetConnectionConnectedNoAddr: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_MarkConnectionDisconnected(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE ipsec_connections`).
		WithArgs(5).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewIPSecSQL(db).MarkConnectionDisconnected(context.Background(), 5); err != nil {
		t.Fatalf("MarkConnectionDisconnected: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- routing-rule upserts / updates ----------------------------------------

func TestIPSecSQL_UpsertConnectionRoutingRuleWGExit(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`INSERT INTO peer_routing_rules`).
		WithArgs(1, 5, 9, "shielded").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewIPSecSQL(db).UpsertConnectionRoutingRuleWGExit(context.Background(), 1, 5, 9, "shielded"); err != nil {
		t.Fatalf("UpsertConnectionRoutingRuleWGExit: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_UpsertConnectionRoutingRuleOVExit(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`INSERT INTO peer_routing_rules`).
		WithArgs(1, 5, 9, "shielded").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewIPSecSQL(db).UpsertConnectionRoutingRuleOVExit(context.Background(), 1, 5, 9, "shielded"); err != nil {
		t.Fatalf("UpsertConnectionRoutingRuleOVExit: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_SetRoutingRuleOpenVPNExit(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE peer_routing_rules`).
		WithArgs(9, 3).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewIPSecSQL(db).SetRoutingRuleOpenVPNExit(context.Background(), 9, 3); err != nil {
		t.Fatalf("SetRoutingRuleOpenVPNExit: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_SetRoutingRuleWireGuardExit(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE peer_routing_rules`).
		WithArgs(9, 3).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewIPSecSQL(db).SetRoutingRuleWireGuardExit(context.Background(), 9, 3); err != nil {
		t.Fatalf("SetRoutingRuleWireGuardExit: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_InsertRoutingEvent(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`INSERT INTO routing_events`).
		WithArgs("agent-1", "auto_route", 5, 9, "shielded", "client_connected", true).
		WillReturnResult(sqlmock.NewResult(0, 1))
	err := NewIPSecSQL(db).InsertRoutingEvent(context.Background(), "agent-1", "auto_route", 5, 9, "shielded", "client_connected", true)
	if err != nil {
		t.Fatalf("InsertRoutingEvent: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- *sql.Row routing lookups ----------------------------------------------

func TestIPSecSQL_GetRoutingRuleForConnectionRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM peer_routing_rules`).
		WithArgs(5).WillReturnRows(sqlmock.NewRows([]string{"id", "policy", "peer", "ovexit", "ipsecexit", "enabled"}).
		AddRow(1, "shielded", nil, nil, nil, true))
	var id int
	var policy string
	var peer, ovexit, ipsecexit interface{}
	var enabled bool
	err := NewIPSecSQL(db).GetRoutingRuleForConnectionRow(context.Background(), 5).Scan(&id, &policy, &peer, &ovexit, &ipsecexit, &enabled)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_GetIPSecExitDetailsRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_overlay_exits`).
		WithArgs(6).WillReturnRows(sqlmock.NewRows([]string{"exit_name", "ns"}).AddRow("exit", "ns0"))
	var name, ns string
	if err := NewIPSecSQL(db).GetIPSecExitDetailsRow(context.Background(), 6).Scan(&name, &ns); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_GetConnectionInterfaceAndProviderRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_connections ic`).
		WithArgs(5).WillReturnRows(sqlmock.NewRows([]string{"iface", "provider"}).AddRow(4, 8))
	var iface, provider int
	if err := NewIPSecSQL(db).GetConnectionInterfaceAndProviderRow(context.Background(), 5).Scan(&iface, &provider); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_GetInterfaceIDByNameAndAgentRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT id FROM ipsec_interfaces WHERE interface_name`).
		WithArgs("ipsec0", "agent-1").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(4))
	var id int
	if err := NewIPSecSQL(db).GetInterfaceIDByNameAndAgentRow(context.Background(), "ipsec0", "agent-1").Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_GetConnectionInterfaceProviderAndPolicyRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_connections ic`).
		WithArgs(5).WillReturnRows(sqlmock.NewRows([]string{"iface", "provider", "policy"}).AddRow(4, 8, "shielded"))
	var iface, provider int
	var policy string
	if err := NewIPSecSQL(db).GetConnectionInterfaceProviderAndPolicyRow(context.Background(), 5).Scan(&iface, &provider, &policy); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_GetExistingRoutingRuleRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM peer_routing_rules`).
		WithArgs(5).WillReturnRows(sqlmock.NewRows([]string{"id", "policy", "peer"}).AddRow(1, "shielded", 9))
	var id, peer int
	var policy string
	if err := NewIPSecSQL(db).GetExistingRoutingRuleRow(context.Background(), 5).Scan(&id, &policy, &peer); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_GetTwinSourceRoutingPolicyRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM interface_twins it`).
		WithArgs(5).WillReturnRows(sqlmock.NewRows([]string{"policy"}).AddRow("shielded"))
	var policy string
	if err := NewIPSecSQL(db).GetTwinSourceRoutingPolicyRow(context.Background(), 5).Scan(&policy); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if policy != "shielded" {
		t.Errorf("got policy=%s", policy)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_InsertAutoRoutingRuleRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`INSERT INTO peer_routing_rules`).
		WithArgs(1, 5, 9, "shielded").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(11))
	var id int
	if err := NewIPSecSQL(db).InsertAutoRoutingRuleRow(context.Background(), 1, 5, 9, "shielded").Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 11 {
		t.Errorf("got id=%d", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- overlay exit list rows + interface PKI setters ------------------------

func TestIPSecSQL_HealthyOverlayExitsRows(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_overlay_exits e`).
		WithArgs("agent-1").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	rows, err := NewIPSecSQL(db).HealthyOverlayExitsRows(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("HealthyOverlayExitsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_AllOverlayExitsForUIRows(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_overlay_exits e`).
		WithArgs("agent-1").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	rows, err := NewIPSecSQL(db).AllOverlayExitsForUIRows(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("AllOverlayExitsForUIRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_SetInterfaceCAAndCert(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE ipsec_interfaces SET ca_id`).
		WithArgs(3, 5, 4).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewIPSecSQL(db).SetInterfaceCAAndCert(context.Background(), 4, 3, 5); err != nil {
		t.Fatalf("SetInterfaceCAAndCert: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_SetInterfaceCA(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE ipsec_interfaces SET ca_id`).
		WithArgs(3, 4).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewIPSecSQL(db).SetInterfaceCA(context.Background(), 4, 3); err != nil {
		t.Fatalf("SetInterfaceCA: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_InsertControlEvent(t *testing.T) {
	// success "start" -> event_type interface_started, nil error_message, ip host
	// only (port stripped). event_details (jsonb) is opaque here.
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`INSERT INTO ipsec_control_events`).
		WithArgs("agent-1", "interface_started", sqlmock.AnyArg(), nil, "1.2.3.4").
		WillReturnResult(sqlmock.NewResult(0, 1))
	err := NewIPSecSQL(db).InsertControlEvent(context.Background(), "agent-1", "ipsec0", "start", true, "ok", "ua", "1.2.3.4:55")
	if err != nil {
		t.Fatalf("InsertControlEvent: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_InsertControlEvent_FailureAndMapping(t *testing.T) {
	// failure "delete" -> event_type interface_deleted, error_message = details,
	// IPv6 host extracted from "[::1]:9".
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`INSERT INTO ipsec_control_events`).
		WithArgs("a2", "interface_deleted", sqlmock.AnyArg(), "boom", "::1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	err := NewIPSecSQL(db).InsertControlEvent(context.Background(), "a2", "ipsec1", "delete", false, "boom", "ua", "[::1]:9")
	if err != nil {
		t.Fatalf("InsertControlEvent failure path: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_GetInterfacePoolDNSAndAgent(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_interfaces WHERE id`).
		WithArgs(4).WillReturnRows(sqlmock.NewRows([]string{"push_dns", "agent_id", "v6pool"}).
		AddRow("{1.1.1.1}", "agent-1", nil))
	dns, agentID, v6, err := NewIPSecSQL(db).GetInterfacePoolDNSAndAgent(context.Background(), 4)
	if err != nil {
		t.Fatalf("GetInterfacePoolDNSAndAgent: %v", err)
	}
	if agentID != "agent-1" || len(dns) != 1 || dns[0] != "1.1.1.1" || v6.Valid {
		t.Errorf("got dns=%v agent=%s v6=%v", dns, agentID, v6)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_GetCertificatePEM(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT certificate_pem FROM ipsec_certificates WHERE id`).
		WithArgs(9).WillReturnRows(sqlmock.NewRows([]string{"pem"}).AddRow("PEM"))
	pem, err := NewIPSecSQL(db).GetCertificatePEM(context.Background(), 9)
	if err != nil || pem != "PEM" {
		t.Fatalf("got pem=%s err=%v", pem, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_GetCertificateCommonName(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT common_name FROM ipsec_certificates WHERE id`).
		WithArgs(9).WillReturnRows(sqlmock.NewRows([]string{"cn"}).AddRow("cn"))
	cn, err := NewIPSecSQL(db).GetCertificateCommonName(context.Background(), 9)
	if err != nil || cn != "cn" {
		t.Fatalf("got cn=%s err=%v", cn, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_GetCertificateAuthorityName(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT name FROM ipsec_certificate_authorities WHERE id`).
		WithArgs(3).WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("CA-1"))
	name, err := NewIPSecSQL(db).GetCertificateAuthorityName(context.Background(), 3)
	if err != nil || name != "CA-1" {
		t.Fatalf("got name=%s err=%v", name, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_GetInterfaceIDByName(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT id FROM ipsec_interfaces WHERE agent_id`).
		WithArgs("agent-1", "ipsec0").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(4))
	id, err := NewIPSecSQL(db).GetInterfaceIDByName(context.Background(), "agent-1", "ipsec0")
	if err != nil || id != 4 {
		t.Fatalf("got id=%d err=%v", id, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_GetInterfaceRowByID(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_interfaces i`).
		WithArgs(4).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(4))
	var id int
	if err := NewIPSecSQL(db).GetInterfaceRowByID(context.Background(), 4).Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 4 {
		t.Errorf("got id=%d", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- twin / connect / clone *sql.Row + INSERT row methods ------------------

func TestIPSecSQL_GetCertificateForRegenPropagationRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_certificates c`).
		WithArgs(9).WillReturnRows(sqlmock.NewRows([]string{"ca_id", "cn", "ctype", "pem", "key", "serial", "fp", "issued", "expires", "agent"}).
		AddRow(3, "cn", "client", "PEM", "ENC", "01", nil, time.Now(), time.Now(), "agent-1"))
	var caID int
	var cn, ctype, pem, key, serial string
	var fp interface{}
	var issued, expires time.Time
	var agentID string
	err := NewIPSecSQL(db).GetCertificateForRegenPropagationRow(context.Background(), 9).
		Scan(&caID, &cn, &ctype, &pem, &key, &serial, &fp, &issued, &expires, &agentID)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if caID != 3 || agentID != "agent-1" {
		t.Errorf("got caID=%d agent=%s", caID, agentID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_GetConnectConnectionByPeerRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	cols := []string{"id", "host", "rid", "lid", "ike", "esp", "ca", "cert", "key"}
	mock.ExpectQuery(`FROM ipsec_connections conn`).
		WithArgs(7, "agent-1").
		WillReturnRows(sqlmock.NewRows(cols).AddRow(5, "vpn.example.com", "rid", "lid", "ike", "esp", "CA", "CERT", "KEY"))
	var id int
	var host, rid, lid, ike, esp, ca, cert, key string
	err := NewIPSecSQL(db).GetConnectConnectionByPeerRow(context.Background(), 7, "agent-1").
		Scan(&id, &host, &rid, &lid, &ike, &esp, &ca, &cert, &key)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 5 || host != "vpn.example.com" {
		t.Errorf("got id=%d host=%s", id, host)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_LoadConnectionForCloneRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_connections c`).
		WithArgs(5).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(5))
	var id int
	if err := NewIPSecSQL(db).LoadConnectionForCloneRow(context.Background(), 5).Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_GetConnectionRoutingRuleRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	cols := []string{"policy", "region", "interval", "cproto", "eproto", "pref"}
	mock.ExpectQuery(`FROM peer_routing_rules WHERE ipsec_connection_id`).
		WithArgs(5).WillReturnRows(sqlmock.NewRows(cols).AddRow("geo_nearest", "", 300, "ipsec", "wireguard", "any"))
	var policy, region, cproto, eproto, pref string
	var interval int
	err := NewIPSecSQL(db).GetConnectionRoutingRuleRow(context.Background(), 5).
		Scan(&policy, &region, &interval, &cproto, &eproto, &pref)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if policy != "geo_nearest" || interval != 300 {
		t.Errorf("got policy=%s interval=%d", policy, interval)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_InsertConnectionRoutingRule(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`INSERT INTO peer_routing_rules`).
		WithArgs(1, 5, "geo_nearest", "", 300, "ipsec", "wireguard", "any").
		WillReturnResult(sqlmock.NewResult(0, 1))
	err := NewIPSecSQL(db).InsertConnectionRoutingRule(context.Background(), 1, 5, "geo_nearest", "", 300, "ipsec", "wireguard", "any")
	if err != nil {
		t.Fatalf("InsertConnectionRoutingRule: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_ListEAPUserSecretsRows(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_eap_users WHERE interface_id`).
		WithArgs(4).WillReturnRows(sqlmock.NewRows([]string{"id", "pw"}).AddRow(1, "ENC"))
	rows, err := NewIPSecSQL(db).ListEAPUserSecretsRows(context.Background(), 4)
	if err != nil {
		t.Fatalf("ListEAPUserSecretsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_InsertOverlayProviderRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`INSERT INTO ipsec_overlay_providers`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).AddRow(7, time.Now(), time.Now()))
	var id int
	var createdAt, updatedAt time.Time
	err := NewIPSecSQL(db).InsertOverlayProviderRow(context.Background(), "agent-1", "prov", "ipsec",
		nil, "psk", nil, nil, nil, nil, nil, nil, nil, nil, true).Scan(&id, &createdAt, &updatedAt)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 7 {
		t.Errorf("got id=%d", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_InsertCertificateAuthorityRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`INSERT INTO ipsec_certificate_authorities`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).AddRow(3, time.Now(), time.Now()))
	var id int
	var createdAt, updatedAt time.Time
	err := NewIPSecSQL(db).InsertCertificateAuthorityRow(context.Background(), "agent-1", "CA", "cn",
		nil, nil, nil, nil, nil, "EC", 384, 3650, "CAPEM", "CAKEY", nil, time.Now(), time.Now()).
		Scan(&id, &createdAt, &updatedAt)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 3 {
		t.Errorf("got id=%d", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_InsertCertificateRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`INSERT INTO ipsec_certificates`).
		WithArgs(3, "cn", "client", "01", "PEM", "ENC", sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow(101, time.Now()))
	var id int
	var createdAt time.Time
	err := NewIPSecSQL(db).InsertCertificateRow(context.Background(), 3, "cn", "client", "01", "PEM", "ENC", time.Now(), time.Now()).
		Scan(&id, &createdAt)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 101 {
		t.Errorf("got id=%d", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
