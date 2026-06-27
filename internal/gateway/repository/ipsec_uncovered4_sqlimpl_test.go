package repository

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// --- interface_control uncovered methods -----------------------------------

func TestInterfaceControlSQL_GetInterfaceControlDetailsWithObfuscationRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM wireguard_interfaces`).
		WithArgs("5").
		WillReturnRows(sqlmock.NewRows([]string{"id", "agent_id", "interface_name", "interface_role", "obfuscation_enabled"}).
			AddRow(5, "agent-1", "wg0", "server", true))
	var id int
	var agentID, name, role string
	var obf bool
	err := NewInterfaceControlSQL(db).GetInterfaceControlDetailsWithObfuscationRow(context.Background(), "5").
		Scan(&id, &agentID, &name, &role, &obf)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 5 || !obf {
		t.Errorf("got id=%d obf=%v", id, obf)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestInterfaceControlSQL_ListInterfacePeersRows(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT id, peer_name FROM wireguard_peers`).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"id", "peer_name"}).AddRow(1, "peer"))
	rows, err := NewInterfaceControlSQL(db).ListInterfacePeersRows(context.Background(), 5)
	if err != nil {
		t.Fatalf("ListInterfacePeersRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestInterfaceControlSQL_ListInterfacePeersWithNamespaceRows(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`network_namespace IS NOT NULL`).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"id", "peer_name"}).AddRow(1, "peer"))
	rows, err := NewInterfaceControlSQL(db).ListInterfacePeersWithNamespaceRows(context.Background(), 5)
	if err != nil {
		t.Fatalf("ListInterfacePeersWithNamespaceRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- ipsec overlay exit list/insert/update ---------------------------------

func TestIPSecSQL_CountOverlayExitsFiltered(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	provider := 3
	active := true
	mock.ExpectQuery(`FROM ipsec_overlay_exits e WHERE 1=1`).
		WithArgs(3, true).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(5))
	n, err := NewIPSecSQL(db).CountOverlayExitsFiltered(context.Background(),
		IPSecOverlayExitListFilter{ProviderID: &provider, IsActive: &active})
	if err != nil || n != 5 {
		t.Fatalf("got n=%d err=%v", n, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_ListOverlayExitsRows(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	country := "US"
	health := "healthy"
	mock.ExpectQuery(`FROM ipsec_overlay_exits e`).
		WithArgs("US", "healthy", 10, 0).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	rows, err := NewIPSecSQL(db).ListOverlayExitsRows(context.Background(),
		IPSecOverlayExitListFilter{CountryCode: &country, HealthStatus: &health, Limit: 10, Offset: 0})
	if err != nil {
		t.Fatalf("ListOverlayExitsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_GetOverlayExitByIDRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_overlay_exits e`).
		WithArgs(6).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(6))
	var id int
	if err := NewIPSecSQL(db).GetOverlayExitByIDRow(context.Background(), 6).Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_FindOverlayInterfaceForProviderRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_interfaces ii`).
		WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(4))
	var id int
	if err := NewIPSecSQL(db).FindOverlayInterfaceForProviderRow(context.Background(), 3).Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 4 {
		t.Errorf("got id=%d", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_InsertOverlayExitRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`INSERT INTO ipsec_overlay_exits`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(9, time.Now(), time.Now()))
	var id int
	var createdAt, updatedAt time.Time
	err := NewIPSecSQL(db).InsertOverlayExitRow(context.Background(), 3, nil, "exit", "host", 500,
		nil, nil, nil, nil, nil, 1, nil, nil, nil).Scan(&id, &createdAt, &updatedAt)
	if err != nil {
		t.Fatalf("InsertOverlayExitRow scan: %v", err)
	}
	if id != 9 {
		t.Errorf("got id=%d", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_UpdateOverlayExitStatus_Active(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`last_connected_at = NOW\(\)`).
		WithArgs(6, true, "healthy").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewIPSecSQL(db).UpdateOverlayExitStatus(context.Background(), 6, true, "healthy"); err != nil {
		t.Fatalf("UpdateOverlayExitStatus: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_UpdateOverlayExitStatus_Inactive(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE ipsec_overlay_exits SET`).
		WithArgs(6, false, "offline").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewIPSecSQL(db).UpdateOverlayExitStatus(context.Background(), 6, false, "offline"); err != nil {
		t.Fatalf("UpdateOverlayExitStatus: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_UpdateOverlayProvider(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE ipsec_overlay_providers SET`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	err := NewIPSecSQL(db).UpdateOverlayProvider(context.Background(), 1, "name", nil, nil, nil, nil, nil, true)
	if err != nil {
		t.Fatalf("UpdateOverlayProvider: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- PKI clone-path row reads ----------------------------------------------

func TestIPSecSQL_FindCAByAgentAndNameExceptIDRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`WHERE agent_id = \$1 AND name = \$2 AND id <> \$3`).
		WithArgs("agent-1", "CA-1", 7).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(8))
	var id int
	if err := NewIPSecSQL(db).FindCAByAgentAndNameExceptIDRow(context.Background(), "agent-1", "CA-1", 7).Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 8 {
		t.Errorf("got id=%d", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_FindCAIDByAgentAndNameRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_certificate_authorities`).
		WithArgs("agent-1", "CA-1").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(8))
	var id int
	if err := NewIPSecSQL(db).FindCAIDByAgentAndNameRow(context.Background(), "agent-1", "CA-1").Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_InsertCloneCertificateAuthorityRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`INSERT INTO ipsec_certificate_authorities`).
		WithArgs("agent-2", "CA-clone", "enckey", 3, "PEM").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(20))
	var id int
	err := NewIPSecSQL(db).InsertCloneCertificateAuthorityRow(context.Background(), "agent-2", "CA-clone", "enckey", 3, "PEM").Scan(&id)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 20 {
		t.Errorf("got id=%d", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_GetSourceIPSecCertForCloneRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_certificates c`).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"certificate_pem", "private_key_encrypted", "certificate_type", "common_name", "fingerprint_sha256", "agent_id"}).
			AddRow("PEM", "ENC", "client", "cn", "fp", "agent-1"))
	var pem, enc, ctype, cn, fp, agentID string
	err := NewIPSecSQL(db).GetSourceIPSecCertForCloneRow(context.Background(), 5).Scan(&pem, &enc, &ctype, &cn, &fp, &agentID)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if pem != "PEM" || ctype != "client" {
		t.Errorf("got pem=%s ctype=%s", pem, ctype)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_FindIPSecCertByFingerprintRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`WHERE ca_id = \$1 AND fingerprint_sha256`).
		WithArgs(3, "fp").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(9))
	var id int
	if err := NewIPSecSQL(db).FindIPSecCertByFingerprintRow(context.Background(), 3, "fp").Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_FindIPSecCertByPEMRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`WHERE ca_id = \$1 AND certificate_pem`).
		WithArgs(3, "PEM").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(9))
	var id int
	if err := NewIPSecSQL(db).FindIPSecCertByPEMRow(context.Background(), 3, "PEM").Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_InsertCloneIPSecCertRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`INSERT INTO ipsec_certificates`).
		WithArgs(20, "key", 5).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(101))
	var id int
	if err := NewIPSecSQL(db).InsertCloneIPSecCertRow(context.Background(), 20, "key", 5).Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 101 {
		t.Errorf("got id=%d", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_GetInterfacePKIRefsRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT ca_id, local_cert_id, interface_name, local_id`).
		WithArgs(4).
		WillReturnRows(sqlmock.NewRows([]string{"ca_id", "local_cert_id", "interface_name", "local_id"}).
			AddRow(3, 5, "ipsec0", "id@example"))
	var caID, localCertID int
	var name, localID string
	err := NewIPSecSQL(db).GetInterfacePKIRefsRow(context.Background(), 4).Scan(&caID, &localCertID, &name, &localID)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if caID != 3 || name != "ipsec0" {
		t.Errorf("got caID=%d name=%s", caID, name)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_GetInterfaceNameAndLocalIDRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT interface_name, local_id FROM ipsec_interfaces`).
		WithArgs(4).
		WillReturnRows(sqlmock.NewRows([]string{"interface_name", "local_id"}).AddRow("ipsec0", "id@example"))
	var name, localID string
	if err := NewIPSecSQL(db).GetInterfaceNameAndLocalIDRow(context.Background(), 4).Scan(&name, &localID); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if name != "ipsec0" {
		t.Errorf("got name=%s", name)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_GetAgentPublicFQDNRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT public_fqdn FROM agent_configurations`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"public_fqdn"}).AddRow("vpn.example.com"))
	var fqdn string
	if err := NewIPSecSQL(db).GetAgentPublicFQDNRow(context.Background(), "agent-1").Scan(&fqdn); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if fqdn != "vpn.example.com" {
		t.Errorf("got fqdn=%s", fqdn)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- connect / routing-apply row reads -------------------------------------

func TestIPSecSQL_GetConnectionCertBlobRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_connections conn`).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"ca", "cert", "key"}).AddRow("CAPEM", "CERTPEM", "KEYENC"))
	var ca, cert, key string
	if err := NewIPSecSQL(db).GetConnectionCertBlobRow(context.Background(), 5).Scan(&ca, &cert, &key); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if ca != "CAPEM" || cert != "CERTPEM" {
		t.Errorf("got ca=%s cert=%s", ca, cert)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_GetConnectionForRoutingApplyRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_connections ic`).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"virtual_ip", "virtual_ip_ipv6", "interface_name", "agent_id", "interface_role", "push_dns"}).
			AddRow("10.100.126.5", nil, "ipsec0", "agent-1", "overlay_clients", "{}"))
	var vip, vip6, name, agentID, role, pushDNS interface{}
	err := NewIPSecSQL(db).GetConnectionForRoutingApplyRow(context.Background(), 5).Scan(&vip, &vip6, &name, &agentID, &role, &pushDNS)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_GetConnectionVIPsAndAgentRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT ic.virtual_ip, ic.virtual_ip_ipv6, ii.agent_id`).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"virtual_ip", "virtual_ip_ipv6", "agent_id"}).
			AddRow("10.100.126.5", nil, "agent-1"))
	var vip, vip6, agentID interface{}
	if err := NewIPSecSQL(db).GetConnectionVIPsAndAgentRow(context.Background(), 5).Scan(&vip, &vip6, &agentID); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_GetConnectionVIPsAgentAndInterfaceRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT ic.virtual_ip, ic.virtual_ip_ipv6, ii.agent_id, ic.interface_id`).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"virtual_ip", "virtual_ip_ipv6", "agent_id", "interface_id"}).
			AddRow("10.100.126.5", nil, "agent-1", 4))
	var vip, vip6, agentID interface{}
	var ifID int
	err := NewIPSecSQL(db).GetConnectionVIPsAgentAndInterfaceRow(context.Background(), 5).Scan(&vip, &vip6, &agentID, &ifID)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if ifID != 4 {
		t.Errorf("got ifID=%d", ifID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_GetClientRoutingAssignmentFnRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`get_client_routing_assignment`).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"exit_protocol", "exit_id", "exit_name", "routing_policy", "namespace", "veth_host", "veth_ns"}).
			AddRow("ipsec", 6, "exit", "shielded", "ns", "10.0.0.1", "10.0.0.2"))
	var proto, exitName, policy, ns, vethHost, vethNs string
	var exitID int
	err := NewIPSecSQL(db).GetClientRoutingAssignmentFnRow(context.Background(), 5).
		Scan(&proto, &exitID, &exitName, &policy, &ns, &vethHost, &vethNs)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if proto != "ipsec" || exitID != 6 {
		t.Errorf("got proto=%s exitID=%d", proto, exitID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
